package port

import (
	"context"

	"zerebro/internal/core/domain"
)

// WhatsAppGateway talks directly to Meta WhatsApp Cloud API (zero Chatwoot middleman).
type WhatsAppGateway interface {
	SendText(ctx context.Context, phoneNumberID, accessToken, toPhone, body string) (waMessageID string, err error)
}

// AIAgentClient calls the internal LangGraph commerce agent service (apps/agent).
type AIAgentClient interface {
	Chat(ctx context.Context, req domain.AgentChatRequest) (*domain.AgentChatResponse, error)
}

type WhatsAppRepository interface {
	UpsertChannel(ctx context.Context, ch *domain.WhatsAppChannel) (*domain.WhatsAppChannel, error)
	GetChannelByOrgID(ctx context.Context, orgID int64) (*domain.WhatsAppChannel, error)
	GetChannelByPhoneNumberID(ctx context.Context, phoneNumberID string) (*domain.WhatsAppChannel, error)
	VerifyWebhookTokenExists(ctx context.Context, verifyToken string) (bool, error)

	CreateRule(ctx context.Context, r *domain.WAAutomationRule) (*domain.WAAutomationRule, error)
	ListRules(ctx context.Context, orgID int64) (domain.WAAutomationRules, error)
	DeleteRule(ctx context.Context, orgID, ruleID int64) error

	UpsertConversation(ctx context.Context, orgID int64, phone, name, preview string, incrementUnread bool) (*domain.Conversation, bool, error)
	ListConversations(ctx context.Context, orgID int64) (domain.Conversations, error)
	GetConversationByID(ctx context.Context, orgID, convID int64) (*domain.Conversation, error)
	SetHumanTakeover(ctx context.Context, orgID, convID int64, takeover bool) (*domain.Conversation, error)
	MarkConversationRead(ctx context.Context, orgID, convID int64) error

	InsertMessage(ctx context.Context, msg *domain.Message) (*domain.Message, error)
	ListMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error)
}

type WhatsAppService interface {
	SaveChannel(ctx context.Context, orgID int64, ch domain.WhatsAppChannel) (*domain.WhatsAppChannel, error)
	GetChannel(ctx context.Context, orgID int64) (*domain.WhatsAppChannel, error)

	CreateRule(ctx context.Context, orgID int64, r domain.WAAutomationRule) (*domain.WAAutomationRule, error)
	ListRules(ctx context.Context, orgID int64) (domain.WAAutomationRules, error)
	DeleteRule(ctx context.Context, orgID, ruleID int64) error

	ListConversations(ctx context.Context, orgID int64) (domain.Conversations, error)
	ListMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error)
	SendManualReply(ctx context.Context, orgID, convID int64, body string) (*domain.Message, error)
	SetHumanTakeover(ctx context.Context, orgID, convID int64, takeover bool) (*domain.Conversation, error)

	VerifyWebhook(ctx context.Context, mode, verifyToken, challenge string) (string, error)
	HandleInbound(ctx context.Context, msg domain.InboundWAMessage) error
}
