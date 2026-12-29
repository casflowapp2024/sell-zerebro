package enums

import "time"

const (
	// Channel types (multi-channel ready: WhatsApp today, Instagram DM next)
	ChannelTypeWhatsApp  = "whatsapp"
	ChannelTypeInstagram = "instagram"
	ChannelFilterAll     = "all"

	// WhatsApp automation modes
	WAModeOff       = "off"
	WAModeRulesOnly = "rules_only"
	WAModeHybrid    = "hybrid"
	WAModeFullAI    = "full_ai"

	// Automation triggers & responses
	WATriggerFirstMessage = "first_message"
	WATriggerKeyword      = "keyword"

	WAResponseText         = "text"
	WAResponseStorefront   = "storefront_cta"
	WAResponseHandoffHuman = "handoff_human"

	// Conversation statuses
	ConvStatusOpen     = "open"
	ConvStatusPending  = "pending"
	ConvStatusResolved = "resolved"
	ConvStatusAll      = "all"

	// Message directions & senders
	MsgDirectionInbound  = "inbound"
	MsgDirectionOutbound = "outbound"

	MsgSenderCustomer = "customer"
	MsgSenderRule     = "rule"
	MsgSenderAI       = "ai"
	MsgSenderHuman    = "human"

	// Message content types
	MsgTypeText     = "text"
	MsgTypeImage    = "image"
	MsgTypeAudio    = "audio"
	MsgTypeDocument = "document"
	MsgTypeVideo    = "video"
	MsgTypeLocation = "location"
	MsgTypeSticker  = "sticker"
	MsgTypeTemplate = "template"
	MsgTypeSystem   = "system"

	// Delivery statuses
	MsgStatusSending   = "sending"
	MsgStatusSent      = "sent"
	MsgStatusDelivered = "delivered"
	MsgStatusRead      = "read"
	MsgStatusFailed    = "failed"

	// Meta Cloud API constants
	MetaGraphAPIBaseURL  = "https://graph.facebook.com/v21.0"
	MetaSignatureHeader  = "X-Hub-Signature-256"
	MetaSignaturePrefix  = "sha256="
	MetaSessionWindowHrs = 24

	// Media upload limits
	MaxInboxImageBytes    = 5 * 1024 * 1024  // 5 MB (Meta limit)
	MaxInboxAudioBytes    = 16 * 1024 * 1024 // 16 MB (Meta limit)
	MaxInboxDocumentBytes = 20 * 1024 * 1024 // 20 MB app cap
	MaxInboxVideoBytes    = 16 * 1024 * 1024 // 16 MB (Meta limit)

	// Encryption & WebSocket defaults
	EncryptedValuePrefix   = "enc:v1:"
	DefaultAIDebounceSec   = 3
	DefaultWSTicketTTLSec  = 30
	WSPingPeriod           = 30 * time.Second
	WSPongWait             = 45 * time.Second
	WSWriteWait            = 10 * time.Second
	WSMaxMessageSize       = 4096
	WSSendBufferSize       = 64
	InboxMediaURLExpiry    = 24 * time.Hour

	// Realtime WebSocket event types
	WSEventMessageCreated       = "message.created"
	WSEventMessageStatusUpdated = "message.status_updated"
	WSEventConversationUpdated  = "conversation.updated"

	// River job kinds & queues
	RiverQueueMessaging      = "messaging"
	RiverJobWAInboundProcess = "wa_inbound_process"
	RiverJobWADebounceAI     = "wa_debounce_ai"
	RiverMaxWorkers          = 20
)

var ValidChannelTypes = map[string]struct{}{
	ChannelTypeWhatsApp:  {},
	ChannelTypeInstagram: {},
}

var ValidConvStatuses = map[string]struct{}{
	ConvStatusOpen:     {},
	ConvStatusPending:  {},
	ConvStatusResolved: {},
}

var ValidWAModes = map[string]struct{}{
	WAModeOff:       {},
	WAModeRulesOnly: {},
	WAModeHybrid:    {},
	WAModeFullAI:    {},
}

var ValidWATriggers = map[string]struct{}{
	WATriggerFirstMessage: {},
	WATriggerKeyword:      {},
}

var ValidWAResponseTypes = map[string]struct{}{
	WAResponseText:         {},
	WAResponseStorefront:   {},
	WAResponseHandoffHuman: {},
}

var ValidMsgStatuses = map[string]struct{}{
	MsgStatusSending:   {},
	MsgStatusSent:      {},
	MsgStatusDelivered: {},
	MsgStatusRead:      {},
	MsgStatusFailed:    {},
}

var AllowedInboxMediaTypes = map[string]string{
	"image/jpeg":      MsgTypeImage,
	"image/png":       MsgTypeImage,
	"image/webp":      MsgTypeImage,
	"audio/ogg":       MsgTypeAudio,
	"audio/mpeg":      MsgTypeAudio,
	"audio/mp4":       MsgTypeAudio,
	"audio/aac":       MsgTypeAudio,
	"audio/amr":       MsgTypeAudio,
	"application/pdf": MsgTypeDocument,
	"video/mp4":       MsgTypeVideo,
}
