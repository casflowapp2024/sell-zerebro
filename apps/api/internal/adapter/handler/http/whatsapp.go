package httphandler

import (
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

type waChannelDTO struct {
	PhoneNumberID      string  `json:"phone_number_id" binding:"required"`
	WABAID             *string `json:"waba_id,omitempty"`
	DisplayPhone       *string `json:"display_phone,omitempty"`
	AccessToken        string  `json:"access_token" binding:"required"`
	WebhookVerifyToken string  `json:"webhook_verify_token" binding:"required"`
	Mode               string  `json:"mode" binding:"required"`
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
	ID                 int64     `json:"id"`
	CustomerPhone      string    `json:"customer_phone"`
	CustomerName       string    `json:"customer_name"`
	IsHumanTakeover    bool      `json:"is_human_takeover"`
	LastMessagePreview string    `json:"last_message_preview"`
	LastMessageAt      time.Time `json:"last_message_at"`
	UnreadCount        int       `json:"unread_count"`
}

type waMessageDTO struct {
	ID         int64     `json:"id"`
	Direction  string    `json:"direction"`
	SenderType string    `json:"sender_type"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

// ======================== Channel & Rules ========================

func (h *WhatsAppHandler) GetChannel(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	ch, err := h.svc.GetChannel(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, waChannelDTO{
		PhoneNumberID:      ch.PhoneNumberID,
		WABAID:             ch.WABAID,
		DisplayPhone:       ch.DisplayPhone,
		AccessToken:        ch.AccessToken,
		WebhookVerifyToken: ch.WebhookVerifyToken,
		Mode:               ch.Mode,
		WelcomeMessage:     ch.WelcomeMessage,
		OutOfHoursMessage:  ch.OutOfHoursMessage,
		IsActive:           ch.IsActive,
	})
}

func (h *WhatsAppHandler) SaveChannel(c *gin.Context) {
	var req waChannelDTO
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
	handleSuccess(c, http.StatusOK, waChannelDTO{
		PhoneNumberID:      saved.PhoneNumberID,
		WABAID:             saved.WABAID,
		DisplayPhone:       saved.DisplayPhone,
		AccessToken:        saved.AccessToken,
		WebhookVerifyToken: saved.WebhookVerifyToken,
		Mode:               saved.Mode,
		WelcomeMessage:     saved.WelcomeMessage,
		OutOfHoursMessage:  saved.OutOfHoursMessage,
		IsActive:           saved.IsActive,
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
	convs, err := h.svc.ListConversations(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]waConversationDTO, len(convs))
	for i, cv := range convs {
		out[i] = waConversationDTO{
			ID:                 cv.ID,
			CustomerPhone:      cv.CustomerPhone,
			CustomerName:       cv.CustomerName,
			IsHumanTakeover:    cv.IsHumanTakeover,
			LastMessagePreview: cv.LastMessagePreview,
			LastMessageAt:      cv.LastMessageAt,
			UnreadCount:        cv.UnreadCount,
		}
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
		out[i] = waMessageDTO{
			ID:         m.ID,
			Direction:  m.Direction,
			SenderType: m.SenderType,
			Body:       m.Body,
			CreatedAt:  m.CreatedAt,
		}
	}
	handleSuccess(c, http.StatusOK, out)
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
	handleSuccess(c, http.StatusCreated, waMessageDTO{
		ID:         m.ID,
		Direction:  m.Direction,
		SenderType: m.SenderType,
		Body:       m.Body,
		CreatedAt:  m.CreatedAt,
	})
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
	handleSuccess(c, http.StatusOK, waConversationDTO{
		ID:                 cv.ID,
		CustomerPhone:      cv.CustomerPhone,
		CustomerName:       cv.CustomerName,
		IsHumanTakeover:    cv.IsHumanTakeover,
		LastMessagePreview: cv.LastMessagePreview,
		LastMessageAt:      cv.LastMessageAt,
		UnreadCount:        cv.UnreadCount,
	})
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
				} `json:"messages"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

func (h *WhatsAppHandler) ReceiveWebhook(c *gin.Context) {
	var payload metaWebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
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
				if m.Type != "text" || m.Text.Body == "" {
					continue
				}
				if err := h.svc.HandleInbound(c.Request.Context(), domain.InboundWAMessage{
					PhoneNumberID: val.Metadata.PhoneNumberID,
					FromPhone:     m.From,
					SenderName:    senderName,
					MessageID:     m.ID,
					TextBody:      m.Text.Body,
				}); err != nil {
					slog.Warn("whatsapp inbound processing error", "phone_number_id", val.Metadata.PhoneNumberID, "error", err)
				}
			}
		}
	}

	c.Status(http.StatusOK)
}
