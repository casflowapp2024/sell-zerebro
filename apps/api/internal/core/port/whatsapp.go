package port

import (
	"context"
	"time"

	"zerebro/internal/core/domain"
)

// SecretCipher encrypts/decrypts channel access tokens and secrets at rest.
type SecretCipher interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(ciphertext string) (string, error)
}

// WhatsAppGateway talks directly to Meta WhatsApp Cloud API (zero Chatwoot middleman).
type WhatsAppGateway interface {
	SendText(ctx context.Context, phoneNumberID, accessToken, toPhone, body string) (waMessageID string, err error)
	SendMedia(ctx context.Context, phoneNumberID, accessToken, toPhone, mediaType, mediaURL, caption, filename string) (waMessageID string, err error)
	DownloadMedia(ctx context.Context, accessToken, mediaID string) (data []byte, mimeType string, err error)
	CheckConnection(ctx context.Context, phoneNumberID, wabaID, accessToken string) (*domain.WAChannelCheckResult, error)
	SubscribeApp(ctx context.Context, wabaID, accessToken string) error
}

// AIAgentClient calls the internal LangGraph commerce agent service (apps/agent).
type AIAgentClient interface {
	Chat(ctx context.Context, req domain.AgentChatRequest) (*domain.AgentChatResponse, error)
}

// MessagingScheduler enqueues asynchronous webhook processing and AI debounce jobs (backed by River on Postgres).
type MessagingScheduler interface {
	EnqueueInbound(ctx context.Context, msg domain.InboundWAMessage) error
	EnqueueAIDebounce(ctx context.Context, orgID, convID int64, delay time.Duration) error
}

type WhatsAppRepository interface {
	UpsertChannel(ctx context.Context, ch *domain.WhatsAppChannel) (*domain.WhatsAppChannel, error)
	GetChannelByOrgID(ctx context.Context, orgID int64) (*domain.WhatsAppChannel, error)
	GetChannelByPhoneNumberID(ctx context.Context, phoneNumberID string) (*domain.WhatsAppChannel, error)
	VerifyWebhookTokenExists(ctx context.Context, verifyToken string) (bool, error)

	CreateRule(ctx context.Context, r *domain.WAAutomationRule) (*domain.WAAutomationRule, error)
	ListRules(ctx context.Context, orgID int64) (domain.WAAutomationRules, error)
	DeleteRule(ctx context.Context, orgID, ruleID int64) error

	UpsertConversation(ctx context.Context, orgID int64, channelType, externalContactID, phone, name, preview string, isInbound bool) (*domain.Conversation, bool, error)
	ListConversations(ctx context.Context, orgID int64, filter domain.ConversationFilter) (domain.Conversations, error)
	GetConversationByID(ctx context.Context, orgID, convID int64) (*domain.Conversation, error)
	SetHumanTakeover(ctx context.Context, orgID, convID int64, takeover bool) (*domain.Conversation, error)
	SetConversationStatus(ctx context.Context, orgID, convID int64, status string) (*domain.Conversation, error)
	MarkConversationRead(ctx context.Context, orgID, convID int64) error

	InsertMessage(ctx context.Context, msg *domain.Message) (*domain.Message, bool, error)
	ListMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error)
	ListPendingInboundMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error)
	UpdateMessageStatusByWAID(ctx context.Context, orgID int64, waMessageID, status string, errorCode, errorReason *string) (*domain.Message, error)

	GetCustomerContextByPhone(ctx context.Context, orgID int64, normalizedPhone string) (*domain.Customer, domain.Orders, error)
}

type WhatsAppService interface {
	SaveChannel(ctx context.Context, orgID int64, ch domain.WhatsAppChannel) (*domain.WhatsAppChannel, error)
	GetChannel(ctx context.Context, orgID int64) (*domain.WhatsAppChannel, error)
	VerifyChannelConnection(ctx context.Context, orgID int64) (*domain.WAChannelCheckResult, error)

	CreateRule(ctx context.Context, orgID int64, r domain.WAAutomationRule) (*domain.WAAutomationRule, error)
	ListRules(ctx context.Context, orgID int64) (domain.WAAutomationRules, error)
	DeleteRule(ctx context.Context, orgID, ruleID int64) error

	ListConversations(ctx context.Context, orgID int64, filter domain.ConversationFilter) (domain.Conversations, error)
	ListMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error)
	GetConversationContext(ctx context.Context, orgID, convID int64) (*domain.ConversationContext, error)
	SendManualReply(ctx context.Context, orgID, convID int64, body string) (*domain.Message, error)
	SendManualMedia(ctx context.Context, orgID, convID int64, filename, contentType string, data []byte, caption string) (*domain.Message, error)
	SetHumanTakeover(ctx context.Context, orgID, convID int64, takeover bool) (*domain.Conversation, error)
	SetConversationStatus(ctx context.Context, orgID, convID int64, status string) (*domain.Conversation, error)

	VerifyWebhook(ctx context.Context, mode, verifyToken, challenge string) (string, error)
	ValidateWebhookSignature(rawBody []byte, signatureHeader string) error
	EnqueueInbound(ctx context.Context, msg domain.InboundWAMessage) error
	ProcessInbound(ctx context.Context, msg domain.InboundWAMessage) error
	ProcessDebouncedAI(ctx context.Context, orgID, convID int64) error
	HandleStatusUpdate(ctx context.Context, upd domain.WAStatusUpdate) error
}
