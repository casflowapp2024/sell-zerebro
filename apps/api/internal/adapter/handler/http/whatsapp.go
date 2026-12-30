package httphandler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/gin-gonic/gin"
)

type WhatsAppHandler struct {
	svc port.WhatsAppService
}

func NewWhatsAppHandler(svc port.WhatsAppService) *WhatsAppHandler {
	return &WhatsAppHandler{svc: svc}
}

type waChannelRequestDTO struct {
	PhoneNumberID      string  `json:"phone_number_id" binding:"required"`
	WABAID             *string `json:"waba_id,omitempty"`
	DisplayPhone       *string `json:"display_phone,omitempty"`
	AccessToken        string  `json:"access_token"`
	AppSecret          *string `json:"app_secret,omitempty"`
	WebhookVerifyToken string  `json:"webhook_verify_token"`
	Mode               string  `json:"mode"`
	WelcomeMessage     string  `json:"welcome_message"`
	OutOfHoursMessage  string  `json:"out_of_hours_message"`
	IsActive           bool    `json:"is_active"`
}

type waChannelCheckDTO struct {
	Connected         bool   `json:"connected"`
	DisplayPhone      string `json:"display_phone,omitempty"`
	VerifiedName      string `json:"verified_name,omitempty"`
	QualityRating     string `json:"quality_rating,omitempty"`
	PhoneStatus       string `json:"phone_status,omitempty"`
	WebhookSubscribed *bool  `json:"webhook_subscribed,omitempty"`
	Error             string `json:"error,omitempty"`
}

type waChannelResponseDTO struct {
	PhoneNumberID      string  `json:"phone_number_id"`
	WABAID             *string `json:"waba_id,omitempty"`
	DisplayPhone       *string `json:"display_phone,omitempty"`
	HasAccessToken     bool    `json:"has_access_token"`
	AccessTokenMasked  string  `json:"access_token_masked"`
	HasAppSecret       bool    `json:"has_app_secret"`
	WebhookVerifyToken string  `json:"webhook_verify_token"`
	Mode               string  `json:"mode"`
	WelcomeMessage     string  `json:"welcome_message"`
	OutOfHoursMessage  string  `json:"out_of_hours_message"`
	IsActive           bool    `json:"is_active"`
}

type waRuleDTO struct {
	ID           int64  `json:"id,omitempty"`
	Name         string `json:"name" binding:"required"`
	TriggerType  string `json:"trigger_type" binding:"required"`
	TriggerValue string `json:"trigger_value"`
	ResponseType string `json:"response_type" binding:"required"`
	ResponseText string `json:"response_text" binding:"required"`
	Priority     int    `json:"priority"`
	IsActive     bool   `json:"is_active"`
}

type waConversationDTO struct {
	ID                     int64      `json:"id"`
	ChannelType            string     `json:"channel_type"`
	ExternalContactID      string     `json:"external_contact_id"`
	CustomerPhone          string     `json:"customer_phone"`
	CustomerName           string     `json:"customer_name"`
	CustomerID             *int64     `json:"customer_id,omitempty"`
	Status                 string     `json:"status"`
	IsHumanTakeover        bool       `json:"is_human_takeover"`
	LastMessagePreview     string     `json:"last_message_preview"`
	LastMessageAt          time.Time  `json:"last_message_at"`
	LastInboundAt          *time.Time `json:"last_inbound_at,omitempty"`
	SessionWindowExpiresAt *time.Time `json:"session_window_expires_at,omitempty"`
	UnreadCount            int        `json:"unread_count"`
}

type waMessageDTO struct {
	ID             int64     `json:"id"`
	ConversationID int64     `json:"conversation_id"`
	ChannelType    string    `json:"channel_type"`
	Direction      string    `json:"direction"`
	SenderType     string    `json:"sender_type"`
	MessageType    string    `json:"message_type"`
	Body           string    `json:"body"`
	MediaURL       string    `json:"media_url,omitempty"`
	MediaMime      *string   `json:"media_mime,omitempty"`
	MediaFilename  *string   `json:"media_filename,omitempty"`
	Caption        *string   `json:"caption,omitempty"`
	Status         string    `json:"status"`
	ErrorCode      *string   `json:"error_code,omitempty"`
	ErrorReason    *string   `json:"error_reason,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type waContextOrderDTO struct {
	ID               int64     `json:"id"`
	PublicCode       string    `json:"public_code"`
	Status           string    `json:"status"`
	PaymentStatus    string    `json:"payment_status"`
	PaymentMethod    string    `json:"payment_method"`
	FulfillmentType  string    `json:"fulfillment_type"`
	DeliveryZoneName *string   `json:"delivery_zone_name,omitempty"`
	DeliveryAddress  *string   `json:"delivery_address,omitempty"`
	Total            float64   `json:"total"`
	CreatedAt        time.Time `json:"created_at"`
}

type waContextCustomerDTO struct {
	ID       int64   `json:"id"`
	FullName string  `json:"full_name"`
	Phone    string  `json:"phone"`
	Email    *string `json:"email,omitempty"`
	Notes    *string `json:"notes,omitempty"`
}

type waConversationContextDTO struct {
	Conversation waConversationDTO     `json:"conversation"`
	Customer     *waContextCustomerDTO `json:"customer,omitempty"`
	RecentOrders []waContextOrderDTO   `json:"recent_orders"`
}

func mapChannelResponse(ch *domain.WhatsAppChannel) waChannelResponseDTO {
	return waChannelResponseDTO{
		PhoneNumberID:      ch.PhoneNumberID,
		WABAID:             ch.WABAID,
		DisplayPhone:       ch.DisplayPhone,
		HasAccessToken:     ch.AccessToken != "",
		AccessTokenMasked:  ch.MaskedAccessToken(),
		HasAppSecret:       ch.AppSecret != nil && *ch.AppSecret != "",
		WebhookVerifyToken: ch.WebhookVerifyToken,
		Mode:               ch.Mode,
		WelcomeMessage:     ch.WelcomeMessage,
		OutOfHoursMessage:  ch.OutOfHoursMessage,
		IsActive:           ch.IsActive,
	}
}

func mapConversationDTO(cv domain.Conversation) waConversationDTO {
	return waConversationDTO{
		ID:                     cv.ID,
		ChannelType:            cv.ChannelType,
		ExternalContactID:      cv.ExternalContactID,
		CustomerPhone:          cv.CustomerPhone,
		CustomerName:           cv.CustomerName,
		CustomerID:             cv.CustomerID,
		Status:                 cv.Status,
		IsHumanTakeover:        cv.IsHumanTakeover,
		LastMessagePreview:     cv.LastMessagePreview,
		LastMessageAt:          cv.LastMessageAt,
		LastInboundAt:          cv.LastInboundAt,
		SessionWindowExpiresAt: cv.SessionWindowExpiresAt(),
		UnreadCount:            cv.UnreadCount,
	}
}

func mapMessageDTO(m domain.Message) waMessageDTO {
	return waMessageDTO{
		ID:             m.ID,
		ConversationID: m.ConversationID,
		ChannelType:    m.ChannelType,
		Direction:      m.Direction,
		SenderType:     m.SenderType,
		MessageType:    m.MessageType,
		Body:           m.Body,
		MediaURL:       m.MediaURL,
		MediaMime:      m.MediaMime,
		MediaFilename:  m.MediaFilename,
		Caption:        m.Caption,
		Status:         m.Status,
		ErrorCode:      m.ErrorCode,
		ErrorReason:    m.ErrorReason,
		CreatedAt:      m.CreatedAt,
	}
}

// ======================== Channel & Rules ========================

func (h *WhatsAppHandler) GetChannel(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	ch, err := h.svc.GetChannel(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, mapChannelResponse(ch))
}

func (h *WhatsAppHandler) SaveChannel(c *gin.Context) {
	var req waChannelRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	saved, err := h.svc.SaveChannel(c.Request.Context(), orgID, domain.WhatsAppChannel{
		PhoneNumberID:      req.PhoneNumberID,
		WABAID:             req.WABAID,
		DisplayPhone:       req.DisplayPhone,
		AccessToken:        req.AccessToken,
		AppSecret:          req.AppSecret,
		WebhookVerifyToken: req.WebhookVerifyToken,
		Mode:               req.Mode,
		WelcomeMessage:     req.WelcomeMessage,
		OutOfHoursMessage:  req.OutOfHoursMessage,
		IsActive:           req.IsActive,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, mapChannelResponse(saved))
}

func (h *WhatsAppHandler) VerifyConnection(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	res, err := h.svc.VerifyChannelConnection(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, waChannelCheckDTO{
		Connected:         res.Connected,
		DisplayPhone:      res.DisplayPhone,
		VerifiedName:      res.VerifiedName,
		QualityRating:     res.QualityRating,
		PhoneStatus:       res.PhoneStatus,
		WebhookSubscribed: res.WebhookSubscribed,
		Error:             res.Error,
	})
}

func (h *WhatsAppHandler) ListRules(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	rules, err := h.svc.ListRules(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]waRuleDTO, len(rules))
	for i, r := range rules {
		out[i] = waRuleDTO{
			ID:           r.ID,
			Name:         r.Name,
			TriggerType:  r.TriggerType,
			TriggerValue: r.TriggerValue,
			ResponseType: r.ResponseType,
			ResponseText: r.ResponseText,
			Priority:     r.Priority,
			IsActive:     r.IsActive,
		}
	}
	handleSuccess(c, http.StatusOK, out)
}

func (h *WhatsAppHandler) CreateRule(c *gin.Context) {
	var req waRuleDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	r, err := h.svc.CreateRule(c.Request.Context(), orgID, domain.WAAutomationRule{
		Name:         req.Name,
		TriggerType:  req.TriggerType,
		TriggerValue: req.TriggerValue,
		ResponseType: req.ResponseType,
		ResponseText: req.ResponseText,
		Priority:     req.Priority,
		IsActive:     req.IsActive,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, waRuleDTO{
		ID:           r.ID,
		Name:         r.Name,
		TriggerType:  r.TriggerType,
		TriggerValue: r.TriggerValue,
		ResponseType: r.ResponseType,
		ResponseText: r.ResponseText,
		Priority:     r.Priority,
		IsActive:     r.IsActive,
	})
}

func (h *WhatsAppHandler) DeleteRule(c *gin.Context) {
	ruleID, err := strconv.ParseInt(c.Param("rule_id"), 10, 64)
	if err != nil || ruleID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	if err := h.svc.DeleteRule(c.Request.Context(), orgID, ruleID); err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, gin.H{"deleted": true})
}

// ======================== Inbox ========================

func (h *WhatsAppHandler) ListConversations(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	filter := domain.ConversationFilter{
		Status:      c.Query("status"),
		ChannelType: c.Query("channel"),
		Query:       c.Query("q"),
	}
	convs, err := h.svc.ListConversations(c.Request.Context(), orgID, filter)
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]waConversationDTO, len(convs))
	for i, cv := range convs {
		out[i] = mapConversationDTO(cv)
	}
	handleSuccess(c, http.StatusOK, out)
}

func (h *WhatsAppHandler) ListMessages(c *gin.Context) {
	convID, err := strconv.ParseInt(c.Param("conv_id"), 10, 64)
	if err != nil || convID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	msgs, err := h.svc.ListMessages(c.Request.Context(), orgID, convID)
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]waMessageDTO, len(msgs))
	for i, m := range msgs {
		out[i] = mapMessageDTO(m)
	}
	handleSuccess(c, http.StatusOK, out)
}

func (h *WhatsAppHandler) GetConversationContext(c *gin.Context) {
	convID, err := strconv.ParseInt(c.Param("conv_id"), 10, 64)
	if err != nil || convID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	ctxData, err := h.svc.GetConversationContext(c.Request.Context(), orgID, convID)
	if err != nil {
		handleError(c, err)
		return
	}

	dto := waConversationContextDTO{
		Conversation: mapConversationDTO(ctxData.Conversation),
		RecentOrders: make([]waContextOrderDTO, len(ctxData.RecentOrders)),
	}
	if ctxData.Customer != nil {
		dto.Customer = &waContextCustomerDTO{
			ID:       ctxData.Customer.ID,
			FullName: ctxData.Customer.FullName,
			Phone:    ctxData.Customer.Phone,
			Email:    ctxData.Customer.Email,
			Notes:    ctxData.Customer.Notes,
		}
	}
	for i, o := range ctxData.RecentOrders {
		dto.RecentOrders[i] = waContextOrderDTO{
			ID:               o.ID,
			PublicCode:       o.PublicCode,
			Status:           o.Status,
			PaymentStatus:    o.PaymentStatus,
			PaymentMethod:    o.PaymentMethod,
			FulfillmentType:  o.FulfillmentType,
			DeliveryZoneName: o.DeliveryZoneName,
			DeliveryAddress:  o.DeliveryAddress,
			Total:            o.Total,
			CreatedAt:        o.CreatedAt,
		}
	}
	handleSuccess(c, http.StatusOK, dto)
}

type replyRequest struct {
	Body string `json:"body" binding:"required"`
}

func (h *WhatsAppHandler) SendReply(c *gin.Context) {
	convID, err := strconv.ParseInt(c.Param("conv_id"), 10, 64)
	if err != nil || convID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	var req replyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	m, err := h.svc.SendManualReply(c.Request.Context(), orgID, convID, req.Body)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, mapMessageDTO(*m))
}

func (h *WhatsAppHandler) SendMedia(c *gin.Context) {
	convID, err := strconv.ParseInt(c.Param("conv_id"), 10, 64)
	if err != nil || convID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, enums.MaxInboxDocumentBytes+1))
	if err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = http.DetectContentType(data)
	}
	caption := c.PostForm("caption")

	orgID := c.GetInt64(enums.ContextKeyOrgID)
	m, err := h.svc.SendManualMedia(c.Request.Context(), orgID, convID, fileHeader.Filename, contentType, data, caption)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, mapMessageDTO(*m))
}

type takeoverRequest struct {
	IsHumanTakeover bool `json:"is_human_takeover"`
}

func (h *WhatsAppHandler) SetTakeover(c *gin.Context) {
	convID, err := strconv.ParseInt(c.Param("conv_id"), 10, 64)
	if err != nil || convID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	var req takeoverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	cv, err := h.svc.SetHumanTakeover(c.Request.Context(), orgID, convID, req.IsHumanTakeover)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, mapConversationDTO(*cv))
}

type convStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (h *WhatsAppHandler) SetStatus(c *gin.Context) {
	convID, err := strconv.ParseInt(c.Param("conv_id"), 10, 64)
	if err != nil || convID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	var req convStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	cv, err := h.svc.SetConversationStatus(c.Request.Context(), orgID, convID, req.Status)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, mapConversationDTO(*cv))
}

// ======================== Direct Meta Cloud API Webhooks ========================

func (h *WhatsAppHandler) VerifyWebhook(c *gin.Context) {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	out, err := h.svc.VerifyWebhook(c.Request.Context(), mode, token, challenge)
	if err != nil {
		c.Status(http.StatusForbidden)
		return
	}
	c.String(http.StatusOK, out)
}

type metaMediaRef struct {
	ID       string `json:"id"`
	MimeType string `json:"mime_type"`
	Caption  string `json:"caption"`
	Filename string `json:"filename"`
}

type metaWebhookPayload struct {
	Entry []struct {
		Changes []struct {
			Value struct {
				Metadata struct {
					PhoneNumberID string `json:"phone_number_id"`
				} `json:"metadata"`
				Contacts []struct {
					Profile struct {
						Name string `json:"name"`
					} `json:"profile"`
					WaID string `json:"wa_id"`
				} `json:"contacts"`
				Messages []struct {
					From string `json:"from"`
					ID   string `json:"id"`
					Type string `json:"type"`
					Text struct {
						Body string `json:"body"`
					} `json:"text"`
					Image    *metaMediaRef `json:"image"`
					Audio    *metaMediaRef `json:"audio"`
					Document *metaMediaRef `json:"document"`
					Video    *metaMediaRef `json:"video"`
					Sticker  *metaMediaRef `json:"sticker"`
					Location *struct {
						Latitude  float64 `json:"latitude"`
						Longitude float64 `json:"longitude"`
						Name      string  `json:"name"`
					} `json:"location"`
				} `json:"messages"`
				Statuses []struct {
					ID     string `json:"id"`
					Status string `json:"status"`
					Errors []struct {
						Code  int    `json:"code"`
						Title string `json:"title"`
					} `json:"errors"`
				} `json:"statuses"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

func (h *WhatsAppHandler) ReceiveWebhook(c *gin.Context) {
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	if err := h.svc.ValidateWebhookSignature(rawBody, c.GetHeader(enums.MetaSignatureHeader)); err != nil {
		slog.Warn("whatsapp webhook invalid signature")
		c.Status(http.StatusForbidden)
		return
	}

	var payload metaWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		c.Status(http.StatusOK)
		return
	}

	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			val := change.Value
			senderName := ""
			if len(val.Contacts) > 0 {
				senderName = val.Contacts[0].Profile.Name
			}

			for _, m := range val.Messages {
				in := domain.InboundWAMessage{
					ChannelType:   enums.ChannelTypeWhatsApp,
					PhoneNumberID: val.Metadata.PhoneNumberID,
					FromPhone:     m.From,
					SenderName:    senderName,
					MessageID:     m.ID,
					MessageType:   m.Type,
				}
				switch m.Type {
				case enums.MsgTypeText:
					if m.Text.Body == "" {
						continue
					}
					in.TextBody = m.Text.Body
				case enums.MsgTypeImage:
					if m.Image != nil {
						in.MediaID, in.MediaMime, in.Caption = m.Image.ID, m.Image.MimeType, m.Image.Caption
					}
				case enums.MsgTypeAudio:
					if m.Audio != nil {
						in.MediaID, in.MediaMime = m.Audio.ID, m.Audio.MimeType
					}
				case enums.MsgTypeDocument:
					if m.Document != nil {
						in.MediaID, in.MediaMime, in.MediaFilename, in.Caption = m.Document.ID, m.Document.MimeType, m.Document.Filename, m.Document.Caption
					}
				case enums.MsgTypeVideo:
					if m.Video != nil {
						in.MediaID, in.MediaMime, in.Caption = m.Video.ID, m.Video.MimeType, m.Video.Caption
					}
				case enums.MsgTypeSticker:
					if m.Sticker != nil {
						in.MediaID, in.MediaMime = m.Sticker.ID, m.Sticker.MimeType
					}
				case enums.MsgTypeLocation:
					if m.Location != nil {
						lat, lng := m.Location.Latitude, m.Location.Longitude
						in.Latitude, in.Longitude, in.LocationName = &lat, &lng, m.Location.Name
					}
				default:
					continue
				}

				if err := h.svc.EnqueueInbound(c.Request.Context(), in); err != nil {
					slog.Warn("whatsapp inbound enqueue error", "phone_number_id", val.Metadata.PhoneNumberID, "error", err)
				}
			}

			for _, st := range val.Statuses {
				upd := domain.WAStatusUpdate{
					PhoneNumberID: val.Metadata.PhoneNumberID,
					WAMessageID:   st.ID,
					Status:        st.Status,
				}
				if len(st.Errors) > 0 {
					upd.ErrorCode = st.Errors[0].Code
					upd.ErrorTitle = st.Errors[0].Title
				}
				if err := h.svc.HandleStatusUpdate(c.Request.Context(), upd); err != nil {
					slog.Warn("whatsapp status update error", "wa_message_id", st.ID, "error", err)
				}
			}
		}
	}

	c.Status(http.StatusOK)
}
