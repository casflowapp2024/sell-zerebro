package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"
)

type WhatsAppService struct {
	waRepo         port.WhatsAppRepository
	orgRepo        port.OrganizationRepository
	storefrontRepo port.StorefrontRepository
	gateway        port.WhatsAppGateway
	aiAgent        port.AIAgentClient
	rootDomain     string
}

func NewWhatsAppService(
	waRepo port.WhatsAppRepository,
	orgRepo port.OrganizationRepository,
	storefrontRepo port.StorefrontRepository,
	gateway port.WhatsAppGateway,
	aiAgent port.AIAgentClient,
	rootDomain string,
) *WhatsAppService {
	return &WhatsAppService{
		waRepo:         waRepo,
		orgRepo:        orgRepo,
		storefrontRepo: storefrontRepo,
		gateway:        gateway,
		aiAgent:        aiAgent,
		rootDomain:     rootDomain,
	}
}

func (s *WhatsAppService) SaveChannel(ctx context.Context, orgID int64, ch domain.WhatsAppChannel) (*domain.WhatsAppChannel, error) {
	ch.OrgID = orgID
	ch.Normalize()
	if err := ch.Validate(); err != nil {
		return nil, err
	}
	return s.waRepo.UpsertChannel(ctx, &ch)
}

func (s *WhatsAppService) GetChannel(ctx context.Context, orgID int64) (*domain.WhatsAppChannel, error) {
	return s.waRepo.GetChannelByOrgID(ctx, orgID)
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

func (s *WhatsAppService) ListConversations(ctx context.Context, orgID int64) (domain.Conversations, error) {
	return s.waRepo.ListConversations(ctx, orgID)
}

func (s *WhatsAppService) ListMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error) {
	_ = s.waRepo.MarkConversationRead(ctx, orgID, convID)
	return s.waRepo.ListMessages(ctx, orgID, convID)
}

func (s *WhatsAppService) SendManualReply(ctx context.Context, orgID, convID int64, body string) (*domain.Message, error) {
	ch, err := s.waRepo.GetChannelByOrgID(ctx, orgID)
	if err != nil {
		return nil, err
	}
	conv, err := s.waRepo.GetConversationByID(ctx, orgID, convID)
	if err != nil {
		return nil, err
	}

	waMsgID, err := s.gateway.SendText(ctx, ch.PhoneNumberID, ch.AccessToken, conv.CustomerPhone, body)
	if err != nil {
		return nil, err
	}

	// Sending a manual reply automatically enables human takeover so bot stays out of the way.
	_, _ = s.waRepo.SetHumanTakeover(ctx, orgID, convID, true)
	_, _, _ = s.waRepo.UpsertConversation(ctx, orgID, conv.CustomerPhone, conv.CustomerName, body, false)

	var idPtr *string
	if waMsgID != "" {
		idPtr = &waMsgID
	}
	return s.waRepo.InsertMessage(ctx, &domain.Message{
		ConversationID: convID,
		OrgID:          orgID,
		Direction:      enums.MsgDirectionOutbound,
		SenderType:     enums.MsgSenderHuman,
		Body:           body,
		WAMessageID:    idPtr,
	})
}

func (s *WhatsAppService) SetHumanTakeover(ctx context.Context, orgID, convID int64, takeover bool) (*domain.Conversation, error) {
	return s.waRepo.SetHumanTakeover(ctx, orgID, convID, takeover)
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

func (s *WhatsAppService) HandleInbound(ctx context.Context, msg domain.InboundWAMessage) error {
	ch, err := s.waRepo.GetChannelByPhoneNumberID(ctx, msg.PhoneNumberID)
	if err != nil {
		return err
	}

	conv, isFirst, err := s.waRepo.UpsertConversation(ctx, ch.OrgID, msg.FromPhone, msg.SenderName, msg.TextBody, true)
	if err != nil {
		return err
	}

	var waID *string
	if msg.MessageID != "" {
		waID = &msg.MessageID
	}
	if _, err := s.waRepo.InsertMessage(ctx, &domain.Message{
		ConversationID: conv.ID,
		OrgID:          ch.OrgID,
		Direction:      enums.MsgDirectionInbound,
		SenderType:     enums.MsgSenderCustomer,
		Body:           msg.TextBody,
		WAMessageID:    waID,
	}); err != nil {
		return err
	}

	org, err := s.orgRepo.GetByID(ctx, ch.OrgID)
	if err != nil {
		return err
	}
	sf, _ := s.storefrontRepo.GetByOrgID(ctx, ch.OrgID)
	rules, _ := s.waRepo.ListRules(ctx, ch.OrgID)

	isOpen := true
	if sf != nil {
		isOpen = sf.IsOpenAt(time.Now().UTC(), org.Timezone)
	}
	storeURL := fmt.Sprintf("https://%s.%s", org.Slug, s.rootDomain)

	eval := domain.EvaluateInbound(*ch, *conv, rules, storeURL, isFirst, isOpen, msg.TextBody)
	if eval.HandoffToHuman {
		_, _ = s.waRepo.SetHumanTakeover(ctx, ch.OrgID, conv.ID, true)
	}

	if eval.ShouldReply {
		outID, err := s.gateway.SendText(ctx, ch.PhoneNumberID, ch.AccessToken, msg.FromPhone, eval.ReplyText)
		if err != nil {
			slog.Error("whatsapp rule reply failed", "org_id", ch.OrgID, "error", err)
			return err
		}
		var outPtr *string
		if outID != "" {
			outPtr = &outID
		}
		_, _ = s.waRepo.InsertMessage(ctx, &domain.Message{
			ConversationID: conv.ID,
			OrgID:          ch.OrgID,
			Direction:      enums.MsgDirectionOutbound,
			SenderType:     enums.MsgSenderRule,
			Body:           eval.ReplyText,
			WAMessageID:    outPtr,
		})
	} else if eval.ForwardToAI && s.aiAgent != nil {
		aiResp, err := s.aiAgent.Chat(ctx, domain.AgentChatRequest{
			OrgID:          ch.OrgID,
			ConversationID: conv.ID,
			CustomerPhone:  msg.FromPhone,
			CustomerName:   conv.CustomerName,
			StoreSlug:      org.Slug,
			StoreURL:       storeURL,
			Mode:           ch.Mode,
			Message:        msg.TextBody,
		})
		if err != nil {
			slog.Error("ai agent call failed", "org_id", ch.OrgID, "conversation_id", conv.ID, "error", err)
			return err
		}
		if aiResp.HandoffToHuman {
			_, _ = s.waRepo.SetHumanTakeover(ctx, ch.OrgID, conv.ID, true)
		}
		if aiResp.Reply != "" {
			outID, err := s.gateway.SendText(ctx, ch.PhoneNumberID, ch.AccessToken, msg.FromPhone, aiResp.Reply)
			if err != nil {
				slog.Error("whatsapp ai reply send failed", "org_id", ch.OrgID, "error", err)
				return err
			}
			var outPtr *string
			if outID != "" {
				outPtr = &outID
			}
			_, _ = s.waRepo.InsertMessage(ctx, &domain.Message{
				ConversationID: conv.ID,
				OrgID:          ch.OrgID,
				Direction:      enums.MsgDirectionOutbound,
				SenderType:     enums.MsgSenderAI,
				Body:           aiResp.Reply,
				WAMessageID:    outPtr,
			})
		}
	}

	return nil
}
