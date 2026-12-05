package domain

import (
	"fmt"
	"strings"
	"time"

	"zerebro/internal/enums"
)

type WhatsAppChannel struct {
	OrgID              int64
	PhoneNumberID      string
	WABAID             *string
	DisplayPhone       *string
	AccessToken        string
	WebhookVerifyToken string
	Mode               string
	WelcomeMessage     string
	OutOfHoursMessage  string
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type WAAutomationRule struct {
	ID           int64
	OrgID        int64
	Name         string
	TriggerType  string
	TriggerValue string
	ResponseType string
	ResponseText string
	Priority     int
	IsActive     bool
	CreatedAt    time.Time
}

type WAAutomationRules []WAAutomationRule

type Conversation struct {
	ID                 int64
	OrgID              int64
	CustomerPhone      string
	CustomerName       string
	IsHumanTakeover    bool
	LastMessagePreview string
	LastMessageAt      time.Time
	UnreadCount        int
	CreatedAt          time.Time
}

type Conversations []Conversation

type Message struct {
	ID             int64
	ConversationID int64
	OrgID          int64
	Direction      string
	SenderType     string
	Body           string
	WAMessageID    *string
	CreatedAt      time.Time
}

type Messages []Message

type InboundWAMessage struct {
	PhoneNumberID string
	FromPhone     string
	SenderName    string
	MessageID     string
	TextBody      string
}

type RuleEvaluation struct {
	ShouldReply     bool
	ReplyText       string
	IncludeStoreURL bool
	HandoffToHuman  bool
	ForwardToAI     bool
}

type AgentChatRequest struct {
	OrgID          int64
	ConversationID int64
	CustomerPhone  string
	CustomerName   string
	StoreSlug      string
	StoreURL       string
	Mode           string
	Message        string
}

type AgentChatResponse struct {
	Reply          string
	HandoffToHuman bool
}

// ======================== Validation ========================

func (c *WhatsAppChannel) Normalize() {
	c.PhoneNumberID = strings.TrimSpace(c.PhoneNumberID)
	c.AccessToken = strings.TrimSpace(c.AccessToken)
	c.WebhookVerifyToken = strings.TrimSpace(c.WebhookVerifyToken)
	c.Mode = strings.ToLower(strings.TrimSpace(c.Mode))
	if c.Mode == "" {
		c.Mode = enums.WAModeRulesOnly
	}
}

func (c WhatsAppChannel) Validate() error {
	if c.PhoneNumberID == "" || c.AccessToken == "" || c.WebhookVerifyToken == "" {
		return ErrBadInput
	}
	if _, ok := enums.ValidWAModes[c.Mode]; !ok {
		return ErrInvalidWAMode
	}
	return nil
}

func (r *WAAutomationRule) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.TriggerType = strings.ToLower(strings.TrimSpace(r.TriggerType))
	r.TriggerValue = strings.TrimSpace(r.TriggerValue)
	r.ResponseType = strings.ToLower(strings.TrimSpace(r.ResponseType))
	r.ResponseText = strings.TrimSpace(r.ResponseText)
}

func (r WAAutomationRule) Validate() error {
	if r.Name == "" || r.ResponseText == "" {
		return ErrInvalidWARule
	}
	if _, ok := enums.ValidWATriggers[r.TriggerType]; !ok {
		return ErrInvalidWARule
	}
	if _, ok := enums.ValidWAResponseTypes[r.ResponseType]; !ok {
		return ErrInvalidWARule
	}
	if r.TriggerType == enums.WATriggerKeyword && r.TriggerValue == "" {
		return ErrInvalidWARule
	}
	return nil
}

// ======================== Zero-Cost Deterministic Rule Engine ========================

// EvaluateInbound decides whether to answer deterministically at $0 LLM cost,
// escalate to a human, stay silent, or forward to the AI sales agent.
func EvaluateInbound(
	channel WhatsAppChannel,
	conv Conversation,
	rules WAAutomationRules,
	storeURL string,
	isFirstMessage bool,
	isStoreOpen bool,
	textBody string,
) RuleEvaluation {
	if !channel.IsActive || channel.Mode == enums.WAModeOff || conv.IsHumanTakeover {
		return RuleEvaluation{}
	}

	if !isStoreOpen && strings.TrimSpace(channel.OutOfHoursMessage) != "" {
		return RuleEvaluation{
			ShouldReply: true,
			ReplyText:   channel.OutOfHoursMessage,
		}
	}

	normText := strings.ToLower(StripAccents(strings.TrimSpace(textBody)))

	// 1. Evaluate active rules in priority order
	for _, rule := range rules {
		if !rule.IsActive {
			continue
		}
		matched := false
		switch rule.TriggerType {
		case enums.WATriggerFirstMessage:
			matched = isFirstMessage
		case enums.WATriggerKeyword:
			for _, kw := range strings.Split(rule.TriggerValue, ",") {
				k := strings.ToLower(StripAccents(strings.TrimSpace(kw)))
				if k != "" && strings.Contains(normText, k) {
					matched = true
					break
				}
			}
		}

		if matched {
			reply := rule.ResponseText
			if rule.ResponseType == enums.WAResponseStorefront && storeURL != "" {
				reply = fmt.Sprintf("%s\n\n%s", reply, storeURL)
			}
			return RuleEvaluation{
				ShouldReply:     true,
				ReplyText:       reply,
				IncludeStoreURL: rule.ResponseType == enums.WAResponseStorefront,
				HandoffToHuman:  rule.ResponseType == enums.WAResponseHandoffHuman,
			}
		}
	}

	// 2. Fallback behavior by configured channel mode
	switch channel.Mode {
	case enums.WAModeRulesOnly:
		if isFirstMessage && strings.TrimSpace(channel.WelcomeMessage) != "" {
			reply := channel.WelcomeMessage
			if storeURL != "" {
				reply = fmt.Sprintf("%s\n\n%s", reply, storeURL)
			}
			return RuleEvaluation{
				ShouldReply:     true,
				ReplyText:       reply,
				IncludeStoreURL: true,
			}
		}
		return RuleEvaluation{}

	case enums.WAModeHybrid, enums.WAModeFullAI:
		return RuleEvaluation{ForwardToAI: true}
	}

	return RuleEvaluation{}
}
