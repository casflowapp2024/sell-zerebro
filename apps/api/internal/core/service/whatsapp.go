package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/google/uuid"
)

type WhatsAppService struct {
	waRepo         port.WhatsAppRepository
	orgRepo        port.OrganizationRepository
	storefrontRepo port.StorefrontRepository
	gateway        port.WhatsAppGateway
	aiAgent        port.AIAgentClient
	storage        port.ObjectStorage
	cipher         port.SecretCipher
	scheduler      port.MessagingScheduler
	broadcaster    port.RealtimeBroadcaster
	rootDomain     string
	metaAppSecret  string
	aiDebounce     time.Duration
}

func NewWhatsAppService(
	waRepo port.WhatsAppRepository,
	orgRepo port.OrganizationRepository,
	storefrontRepo port.StorefrontRepository,
	gateway port.WhatsAppGateway,
	aiAgent port.AIAgentClient,
	storage port.ObjectStorage,
	cipher port.SecretCipher,
	scheduler port.MessagingScheduler,
	broadcaster port.RealtimeBroadcaster,
	rootDomain string,
	metaAppSecret string,
	aiDebounce time.Duration,
) *WhatsAppService {
	return &WhatsAppService{
		waRepo:         waRepo,
		orgRepo:        orgRepo,
		storefrontRepo: storefrontRepo,
		gateway:        gateway,
		aiAgent:        aiAgent,
		storage:        storage,
		cipher:         cipher,
		scheduler:      scheduler,
		broadcaster:    broadcaster,
		rootDomain:     rootDomain,
		metaAppSecret:  metaAppSecret,
		aiDebounce:     aiDebounce,
	}
}

func (s *WhatsAppService) SaveChannel(ctx context.Context, orgID int64, ch domain.WhatsAppChannel) (*domain.WhatsAppChannel, error) {
	ch.OrgID = orgID
	ch.Normalize()

	existing, err := s.waRepo.GetChannelByOrgID(ctx, orgID)
	hasExisting := err == nil && existing != nil && existing.AccessToken != ""
	if err != nil && !errors.Is(err, domain.ErrWhatsAppNotConfigured) {
		return nil, err
	}
	if ch.WebhookVerifyToken == "" {
		if existing != nil && existing.WebhookVerifyToken != "" {
			ch.WebhookVerifyToken = existing.WebhookVerifyToken
		} else {
			ch.WebhookVerifyToken = "zrb_" + uuid.NewString()[:18]
		}
	}
	if err := ch.Validate(hasExisting); err != nil {
		return nil, err
	}

	if ch.AccessToken == "" && hasExisting {
		ch.AccessToken = existing.AccessToken
	} else if s.cipher != nil {
		enc, err := s.cipher.Encrypt(ch.AccessToken)
		if err != nil {
			return nil, err
		}
		ch.AccessToken = enc
	}
	if ch.AppSecret != nil && s.cipher != nil {
		enc, err := s.cipher.Encrypt(*ch.AppSecret)
		if err != nil {
			return nil, err
		}
		ch.AppSecret = &enc
	}

	saved, err := s.waRepo.UpsertChannel(ctx, &ch)
	if err != nil {
		return nil, err
	}

	result, err := s.decryptChannel(saved)
	if err != nil {
		return nil, err
	}

	if result.WABAID != nil && *result.WABAID != "" && result.AccessToken != "" {
		if err := s.gateway.SubscribeApp(ctx, *result.WABAID, result.AccessToken); err != nil {
			slog.Warn("whatsapp subscribe app to waba failed", "org_id", orgID, "waba_id", *result.WABAID, "error", err)
		}
	}

	return result, nil
}

func (s *WhatsAppService) GetChannel(ctx context.Context, orgID int64) (*domain.WhatsAppChannel, error) {
	ch, err := s.waRepo.GetChannelByOrgID(ctx, orgID)
	if err != nil {
		return nil, err
	}
	return s.decryptChannel(ch)
}

func (s *WhatsAppService) VerifyChannelConnection(ctx context.Context, orgID int64) (*domain.WAChannelCheckResult, error) {
	ch, err := s.GetChannel(ctx, orgID)
	if err != nil {
		return nil, err
	}
	wabaID := ""
	if ch.WABAID != nil {
		wabaID = *ch.WABAID
	}
	if wabaID != "" && ch.AccessToken != "" {
		if err := s.gateway.SubscribeApp(ctx, wabaID, ch.AccessToken); err != nil {
			slog.Warn("whatsapp subscribe app to waba failed", "org_id", orgID, "waba_id", wabaID, "error", err)
		}
	}
	return s.gateway.CheckConnection(ctx, ch.PhoneNumberID, wabaID, ch.AccessToken)
}

func (s *WhatsAppService) CreateRule(ctx context.Context, orgID int64, r domain.WAAutomationRule) (*domain.WAAutomationRule, error) {
	r.OrgID = orgID
	r.Normalize()
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return s.waRepo.CreateRule(ctx, &r)
}

func (s *WhatsAppService) ListRules(ctx context.Context, orgID int64) (domain.WAAutomationRules, error) {
	return s.waRepo.ListRules(ctx, orgID)
}

func (s *WhatsAppService) DeleteRule(ctx context.Context, orgID, ruleID int64) error {
	return s.waRepo.DeleteRule(ctx, orgID, ruleID)
}

func (s *WhatsAppService) ListConversations(ctx context.Context, orgID int64, filter domain.ConversationFilter) (domain.Conversations, error) {
	filter.Normalize()
	return s.waRepo.ListConversations(ctx, orgID, filter)
}

func (s *WhatsAppService) ListMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error) {
	_ = s.waRepo.MarkConversationRead(ctx, orgID, convID)
	msgs, err := s.waRepo.ListMessages(ctx, orgID, convID)
	if err != nil {
		return nil, err
	}
	for i := range msgs {
		s.hydrateMediaURL(&msgs[i])
	}
	return msgs, nil
}

func (s *WhatsAppService) GetConversationContext(ctx context.Context, orgID, convID int64) (*domain.ConversationContext, error) {
	conv, err := s.waRepo.GetConversationByID(ctx, orgID, convID)
	if err != nil {
		return nil, err
	}
	normPhone := domain.NormalizePhoneE164(conv.CustomerPhone)
	cust, orders, err := s.waRepo.GetCustomerContextByPhone(ctx, orgID, normPhone)
	if err != nil {
		return nil, err
	}
	return &domain.ConversationContext{
		Conversation: *conv,
		Customer:     cust,
		RecentOrders: orders,
	}, nil
}

func (s *WhatsAppService) SendManualReply(ctx context.Context, orgID, convID int64, body string) (*domain.Message, error) {
	ch, err := s.GetChannel(ctx, orgID)
	if err != nil {
		return nil, err
	}
	conv, err := s.waRepo.GetConversationByID(ctx, orgID, convID)
	if err != nil {
		return nil, err
	}
	if err := conv.CanSendFreeform(time.Now().UTC()); err != nil {
		return nil, err
	}

	waMsgID, err := s.gateway.SendText(ctx, ch.PhoneNumberID, ch.AccessToken, conv.CustomerPhone, body)
	if err != nil {
		return nil, err
	}

	updatedConv, _ := s.waRepo.SetHumanTakeover(ctx, orgID, convID, true)
	updatedConv, _, _ = s.waRepo.UpsertConversation(ctx, orgID, conv.ChannelType, conv.ExternalContactID, conv.CustomerPhone, conv.CustomerName, body, false)

	var idPtr *string
	if waMsgID != "" {
		idPtr = &waMsgID
	}
	saved, _, err := s.waRepo.InsertMessage(ctx, &domain.Message{
		ConversationID: convID,
		OrgID:          orgID,
		ChannelType:    conv.ChannelType,
		Direction:      enums.MsgDirectionOutbound,
		SenderType:     enums.MsgSenderHuman,
		MessageType:    enums.MsgTypeText,
		Body:           body,
		Status:         enums.MsgStatusSent,
		WAMessageID:    idPtr,
	})
	if err != nil {
		return nil, err
	}
	s.publishMessageAndConv(orgID, saved, updatedConv)
	return saved, nil
}

func (s *WhatsAppService) SendManualMedia(ctx context.Context, orgID, convID int64, filename, contentType string, data []byte, caption string) (*domain.Message, error) {
	if s.storage == nil || !s.storage.Enabled() {
		return nil, domain.ErrStorageNotConfigured
	}
	msgType, ext, err := domain.ValidateMediaUpload(filename, contentType, int64(len(data)))
	if err != nil {
		return nil, err
	}

	ch, err := s.GetChannel(ctx, orgID)
	if err != nil {
		return nil, err
	}
	conv, err := s.waRepo.GetConversationByID(ctx, orgID, convID)
	if err != nil {
		return nil, err
	}
	if err := conv.CanSendFreeform(time.Now().UTC()); err != nil {
		return nil, err
	}

	key := fmt.Sprintf("orgs/%d/inbox/%d/%s%s", orgID, convID, uuid.NewString(), ext)
	if err := s.storage.PutObject(ctx, key, contentType, data); err != nil {
		return nil, err
	}
	mediaURL := s.storage.ResolvePublicURL(key, enums.InboxMediaURLExpiry)

	waMsgID, err := s.gateway.SendMedia(ctx, ch.PhoneNumberID, ch.AccessToken, conv.CustomerPhone, msgType, mediaURL, caption, filename)
	if err != nil {
		return nil, err
	}

	preview := caption
	if preview == "" {
		preview = domain.InboundWAMessage{MessageType: msgType, MediaFilename: filename}.DisplayBody()
	}
	_, _ = s.waRepo.SetHumanTakeover(ctx, orgID, convID, true)
	updatedConv, _, _ := s.waRepo.UpsertConversation(ctx, orgID, conv.ChannelType, conv.ExternalContactID, conv.CustomerPhone, conv.CustomerName, preview, false)

	var idPtr, capPtr, fnPtr *string
	if waMsgID != "" {
		idPtr = &waMsgID
	}
	if caption != "" {
		capPtr = &caption
	}
	if filename != "" {
		fnPtr = &filename
	}
	saved, _, err := s.waRepo.InsertMessage(ctx, &domain.Message{
		ConversationID: convID,
		OrgID:          orgID,
		ChannelType:    conv.ChannelType,
		Direction:      enums.MsgDirectionOutbound,
		SenderType:     enums.MsgSenderHuman,
		MessageType:    msgType,
		Body:           preview,
		MediaKey:       &key,
		MediaMime:      &contentType,
		MediaFilename:  fnPtr,
		Caption:        capPtr,
		Status:         enums.MsgStatusSent,
		WAMessageID:    idPtr,
	})
	if err != nil {
		return nil, err
	}
	s.hydrateMediaURL(saved)
	s.publishMessageAndConv(orgID, saved, updatedConv)
	return saved, nil
}

func (s *WhatsAppService) SetHumanTakeover(ctx context.Context, orgID, convID int64, takeover bool) (*domain.Conversation, error) {
	conv, err := s.waRepo.SetHumanTakeover(ctx, orgID, convID, takeover)
	if err != nil {
		return nil, err
	}
	s.publishConv(orgID, conv)
	return conv, nil
}

func (s *WhatsAppService) SetConversationStatus(ctx context.Context, orgID, convID int64, status string) (*domain.Conversation, error) {
	validStatus, err := domain.ValidateConvStatus(status)
	if err != nil {
		return nil, err
	}
	conv, err := s.waRepo.SetConversationStatus(ctx, orgID, convID, validStatus)
	if err != nil {
		return nil, err
	}
	s.publishConv(orgID, conv)
	return conv, nil
}

func (s *WhatsAppService) VerifyWebhook(ctx context.Context, mode, verifyToken, challenge string) (string, error) {
	if mode != "subscribe" || verifyToken == "" {
		return "", domain.ErrWebhookVerifyFailed
	}
	ok, err := s.waRepo.VerifyWebhookTokenExists(ctx, verifyToken)
	if err != nil || !ok {
		return "", domain.ErrWebhookVerifyFailed
	}
	return challenge, nil
}

func (s *WhatsAppService) ValidateWebhookSignature(rawBody []byte, signatureHeader string) error {
	if !domain.VerifyMetaSignature(rawBody, signatureHeader, s.metaAppSecret) {
		return domain.ErrInvalidWebhookSignature
	}
	return nil
}

func (s *WhatsAppService) EnqueueInbound(ctx context.Context, msg domain.InboundWAMessage) error {
	if s.scheduler != nil {
		return s.scheduler.EnqueueInbound(ctx, msg)
	}
	return s.ProcessInbound(ctx, msg)
}

func (s *WhatsAppService) ProcessInbound(ctx context.Context, msg domain.InboundWAMessage) error {
	chRaw, err := s.waRepo.GetChannelByPhoneNumberID(ctx, msg.PhoneNumberID)
	if err != nil {
		return err
	}
	ch, err := s.decryptChannel(chRaw)
	if err != nil {
		return err
	}

	chType := domain.NormalizeChannelType(msg.ChannelType)
	normPhone := domain.NormalizePhoneE164(msg.FromPhone)
	body := msg.DisplayBody()

	var mediaKeyPtr, mediaMimePtr, mediaFilenamePtr, captionPtr *string
	if msg.MediaID != "" && s.storage != nil && s.storage.Enabled() {
		data, mimeType, dlErr := s.gateway.DownloadMedia(ctx, ch.AccessToken, msg.MediaID)
		if dlErr != nil {
			slog.Warn("meta media download failed", "org_id", ch.OrgID, "media_id", msg.MediaID, "error", dlErr)
		} else {
			if mimeType == "" {
				mimeType = msg.MediaMime
			}
			_, ext, valErr := domain.ValidateMediaUpload(msg.MediaFilename, mimeType, int64(len(data)))
			if valErr == nil {
				key := fmt.Sprintf("orgs/%d/inbox/in/%s%s", ch.OrgID, uuid.NewString(), ext)
				if putErr := s.storage.PutObject(ctx, key, mimeType, data); putErr == nil {
					mediaKeyPtr = &key
					mediaMimePtr = &mimeType
				}
			}
		}
	}
	if msg.MediaFilename != "" {
		fn := msg.MediaFilename
		mediaFilenamePtr = &fn
	}
	if msg.Caption != "" {
		cp := msg.Caption
		captionPtr = &cp
	}

	conv, isFirst, err := s.waRepo.UpsertConversation(ctx, ch.OrgID, chType, normPhone, normPhone, msg.SenderName, body, true)
	if err != nil {
		return err
	}

	var waID *string
	if msg.MessageID != "" {
		waID = &msg.MessageID
	}
	savedMsg, inserted, err := s.waRepo.InsertMessage(ctx, &domain.Message{
		ConversationID: conv.ID,
		OrgID:          ch.OrgID,
		ChannelType:    chType,
		Direction:      enums.MsgDirectionInbound,
		SenderType:     enums.MsgSenderCustomer,
		MessageType:    msg.MessageType,
		Body:           body,
		MediaKey:       mediaKeyPtr,
		MediaMime:      mediaMimePtr,
		MediaFilename:  mediaFilenamePtr,
		Caption:        captionPtr,
		Status:         enums.MsgStatusDelivered,
		WAMessageID:    waID,
	})
	if err != nil {
		return err
	}
	if !inserted {
		// Duplicate webhook retry from Meta — already processed.
		return nil
	}
	s.hydrateMediaURL(savedMsg)
	s.publishMessageAndConv(ch.OrgID, savedMsg, conv)

	org, err := s.orgRepo.GetByID(ctx, ch.OrgID)
	if err != nil {
		return err
	}
	sf, _ := s.storefrontRepo.GetByOrgID(ctx, ch.OrgID)
	domains, _ := s.storefrontRepo.ListCustomDomains(ctx, ch.OrgID)
	rules, _ := s.waRepo.ListRules(ctx, ch.OrgID)

	isOpen := true
	if sf != nil {
		isOpen = sf.IsOpenAt(time.Now().UTC(), org.Timezone)
	}
	storeURL := domain.ResolveStorePublicURL(org.Slug, s.rootDomain, domains)

	eval := domain.EvaluateInbound(*ch, *conv, rules, storeURL, isFirst, isOpen, body)
	if eval.HandoffToHuman {
		if updated, err := s.waRepo.SetHumanTakeover(ctx, ch.OrgID, conv.ID, true); err == nil {
			s.publishConv(ch.OrgID, updated)
		}
	}

	if eval.ShouldReply {
		outID, err := s.gateway.SendText(ctx, ch.PhoneNumberID, ch.AccessToken, normPhone, eval.ReplyText)
		if err != nil {
			slog.Error("whatsapp rule reply failed", "org_id", ch.OrgID, "error", err)
			return err
		}
		var outPtr *string
		if outID != "" {
			outPtr = &outID
		}
		ruleMsg, _, _ := s.waRepo.InsertMessage(ctx, &domain.Message{
			ConversationID: conv.ID,
			OrgID:          ch.OrgID,
			ChannelType:    chType,
			Direction:      enums.MsgDirectionOutbound,
			SenderType:     enums.MsgSenderRule,
			MessageType:    enums.MsgTypeText,
			Body:           eval.ReplyText,
			Status:         enums.MsgStatusSent,
			WAMessageID:    outPtr,
		})
		updatedConv, _, _ := s.waRepo.UpsertConversation(ctx, ch.OrgID, chType, normPhone, normPhone, conv.CustomerName, eval.ReplyText, false)
		s.publishMessageAndConv(ch.OrgID, ruleMsg, updatedConv)
	} else if eval.ForwardToAI && s.aiAgent != nil {
		if s.scheduler != nil && s.aiDebounce > 0 {
			return s.scheduler.EnqueueAIDebounce(ctx, ch.OrgID, conv.ID, s.aiDebounce)
		}
		return s.ProcessDebouncedAI(ctx, ch.OrgID, conv.ID)
	}

	return nil
}

func (s *WhatsAppService) ProcessDebouncedAI(ctx context.Context, orgID, convID int64) error {
	if s.aiAgent == nil {
		return nil
	}
	ch, err := s.GetChannel(ctx, orgID)
	if err != nil {
		return err
	}
	conv, err := s.waRepo.GetConversationByID(ctx, orgID, convID)
	if err != nil {
		return err
	}
	if !ch.IsActive || conv.IsHumanTakeover {
		return nil
	}

	pending, err := s.waRepo.ListPendingInboundMessages(ctx, orgID, convID)
	if err != nil {
		return err
	}
	combined := pending.CombineInboundBodies()
	if combined == "" {
		return nil
	}

	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return err
	}
	domains, _ := s.storefrontRepo.ListCustomDomains(ctx, orgID)
	storeURL := domain.ResolveStorePublicURL(org.Slug, s.rootDomain, domains)

	aiResp, err := s.aiAgent.Chat(ctx, domain.AgentChatRequest{
		OrgID:          orgID,
		ConversationID: conv.ID,
		CustomerPhone:  conv.CustomerPhone,
		CustomerName:   conv.CustomerName,
		StoreSlug:      org.Slug,
		StoreURL:       storeURL,
		Mode:           ch.Mode,
		Message:        combined,
	})
	if err != nil {
		slog.Error("ai agent call failed", "org_id", orgID, "conversation_id", conv.ID, "error", err)
		return err
	}
	if aiResp.HandoffToHuman {
		if updated, err := s.waRepo.SetHumanTakeover(ctx, orgID, conv.ID, true); err == nil {
			s.publishConv(orgID, updated)
		}
	}
	if aiResp.Reply != "" {
		outID, err := s.gateway.SendText(ctx, ch.PhoneNumberID, ch.AccessToken, conv.CustomerPhone, aiResp.Reply)
		if err != nil {
			slog.Error("whatsapp ai reply send failed", "org_id", orgID, "error", err)
			return err
		}
		var outPtr *string
		if outID != "" {
			outPtr = &outID
		}
		aiMsg, _, _ := s.waRepo.InsertMessage(ctx, &domain.Message{
			ConversationID: conv.ID,
			OrgID:          orgID,
			ChannelType:    conv.ChannelType,
			Direction:      enums.MsgDirectionOutbound,
			SenderType:     enums.MsgSenderAI,
			MessageType:    enums.MsgTypeText,
			Body:           aiResp.Reply,
			Status:         enums.MsgStatusSent,
			WAMessageID:    outPtr,
		})
		updatedConv, _, _ := s.waRepo.UpsertConversation(ctx, orgID, conv.ChannelType, conv.ExternalContactID, conv.CustomerPhone, conv.CustomerName, aiResp.Reply, false)
		s.publishMessageAndConv(orgID, aiMsg, updatedConv)
	}
	return nil
}

func (s *WhatsAppService) HandleStatusUpdate(ctx context.Context, upd domain.WAStatusUpdate) error {
	status, ok := domain.NormalizeMetaDeliveryStatus(upd.Status)
	if !ok || upd.WAMessageID == "" {
		return nil
	}
	ch, err := s.waRepo.GetChannelByPhoneNumberID(ctx, upd.PhoneNumberID)
	if err != nil {
		return err
	}
	var errCodePtr, errReasonPtr *string
	if status == enums.MsgStatusFailed {
		if upd.ErrorCode > 0 {
			codeStr := fmt.Sprintf("%d", upd.ErrorCode)
			errCodePtr = &codeStr
		}
		reason := domain.MapMetaErrorCode(upd.ErrorCode, upd.ErrorTitle)
		errReasonPtr = &reason
	}
	updated, err := s.waRepo.UpdateMessageStatusByWAID(ctx, ch.OrgID, upd.WAMessageID, status, errCodePtr, errReasonPtr)
	if err != nil || updated == nil {
		return err
	}
	if s.broadcaster != nil {
		s.broadcaster.Publish(ch.OrgID, domain.RealtimeEvent{
			Type:           enums.WSEventMessageStatusUpdated,
			ChannelType:    updated.ChannelType,
			OrgID:          ch.OrgID,
			ConversationID: updated.ConversationID,
			Payload: map[string]any{
				"id":              updated.ID,
				"conversation_id": updated.ConversationID,
				"wa_message_id":   updated.WAMessageID,
				"status":          updated.Status,
				"error_code":      updated.ErrorCode,
				"error_reason":    updated.ErrorReason,
			},
		})
	}
	return nil
}

func (s *WhatsAppService) decryptChannel(ch *domain.WhatsAppChannel) (*domain.WhatsAppChannel, error) {
	if ch == nil || s.cipher == nil {
		return ch, nil
	}
	plainToken, err := s.cipher.Decrypt(ch.AccessToken)
	if err != nil {
		return nil, err
	}
	ch.AccessToken = plainToken
	if ch.AppSecret != nil {
		plainSecret, err := s.cipher.Decrypt(*ch.AppSecret)
		if err != nil {
			return nil, err
		}
		ch.AppSecret = &plainSecret
	}
	return ch, nil
}

func (s *WhatsAppService) hydrateMediaURL(msg *domain.Message) {
	if msg == nil || msg.MediaKey == nil || *msg.MediaKey == "" || s.storage == nil {
		return
	}
	msg.MediaURL = s.storage.ResolvePublicURL(*msg.MediaKey, enums.InboxMediaURLExpiry)
}

func (s *WhatsAppService) publishMessageAndConv(orgID int64, msg *domain.Message, conv *domain.Conversation) {
	if s.broadcaster == nil {
		return
	}
	if msg != nil {
		s.broadcaster.Publish(orgID, domain.RealtimeEvent{
			Type:           enums.WSEventMessageCreated,
			ChannelType:    msg.ChannelType,
			OrgID:          orgID,
			ConversationID: msg.ConversationID,
			Payload: map[string]any{
				"id":              msg.ID,
				"conversation_id": msg.ConversationID,
				"channel_type":    msg.ChannelType,
				"direction":       msg.Direction,
				"sender_type":     msg.SenderType,
				"message_type":    msg.MessageType,
				"body":            msg.Body,
				"media_url":       msg.MediaURL,
				"media_mime":      msg.MediaMime,
				"media_filename":  msg.MediaFilename,
				"caption":         msg.Caption,
				"status":          msg.Status,
				"error_code":      msg.ErrorCode,
				"error_reason":    msg.ErrorReason,
				"created_at":      msg.CreatedAt,
			},
		})
	}
	s.publishConv(orgID, conv)
}

func (s *WhatsAppService) publishConv(orgID int64, conv *domain.Conversation) {
	if s.broadcaster == nil || conv == nil {
		return
	}
	s.broadcaster.Publish(orgID, domain.RealtimeEvent{
		Type:           enums.WSEventConversationUpdated,
		ChannelType:    conv.ChannelType,
		OrgID:          orgID,
		ConversationID: conv.ID,
		Payload: map[string]any{
			"id":                        conv.ID,
			"channel_type":              conv.ChannelType,
			"external_contact_id":       conv.ExternalContactID,
			"customer_phone":            conv.CustomerPhone,
			"customer_name":             conv.CustomerName,
			"customer_id":               conv.CustomerID,
			"status":                    conv.Status,
			"is_human_takeover":         conv.IsHumanTakeover,
			"last_message_preview":      conv.LastMessagePreview,
			"last_message_at":           conv.LastMessageAt,
			"last_inbound_at":           conv.LastInboundAt,
			"session_window_expires_at": conv.SessionWindowExpiresAt(),
			"unread_count":              conv.UnreadCount,
		},
	})
}
