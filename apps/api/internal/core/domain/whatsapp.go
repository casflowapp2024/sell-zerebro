package domain

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"zerebro/internal/enums"
)

type WhatsAppChannel struct {
	OrgID              int64
	PhoneNumberID      string
	WABAID             *string
	DisplayPhone       *string
	AccessToken        string
	AppSecret          *string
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
	ChannelType        string
	ExternalContactID  string
	CustomerPhone      string
	CustomerName       string
	CustomerID         *int64
	Status             string
	IsHumanTakeover    bool
	LastMessagePreview string
	LastMessageAt      time.Time
	LastInboundAt      *time.Time
	UnreadCount        int
	CreatedAt          time.Time
}

type Conversations []Conversation

type ConversationFilter struct {
	Status      string
	ChannelType string
	Query       string
}

type Message struct {
	ID             int64
	ConversationID int64
	OrgID          int64
	ChannelType    string
	Direction      string
	SenderType     string
	MessageType    string
	Body           string
	MediaKey       *string
	MediaURL       string
	MediaMime      *string
	MediaFilename  *string
	Caption        *string
	Status         string
	ErrorCode      *string
	ErrorReason    *string
	WAMessageID    *string
	CreatedAt      time.Time
}

type Messages []Message

type InboundWAMessage struct {
	ChannelType   string
	PhoneNumberID string
	FromPhone     string
	SenderName    string
	MessageID     string
	MessageType   string
	TextBody      string
	MediaID       string
	MediaMime     string
	MediaFilename string
	Caption       string
	Latitude      *float64
	Longitude     *float64
	LocationName  string
}

type WAStatusUpdate struct {
	PhoneNumberID string
	WAMessageID   string
	Status        string
	ErrorCode     int
	ErrorTitle    string
}

type ConversationContext struct {
	Conversation Conversation
	Customer     *Customer
	RecentOrders Orders
}

type RealtimeEvent struct {
	Type           string `json:"type"`
	ChannelType    string `json:"channel_type"`
	OrgID          int64  `json:"org_id"`
	ConversationID int64  `json:"conversation_id,omitempty"`
	Payload        any    `json:"payload"`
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

type WAChannelCheckResult struct {
	Connected         bool
	DisplayPhone      string
	VerifiedName      string
	QualityRating     string
	PhoneStatus       string
	WebhookSubscribed *bool
	Error             string
}

// ======================== Channel & Rule Validation ========================

func (c *WhatsAppChannel) Normalize() {
	c.PhoneNumberID = strings.TrimSpace(c.PhoneNumberID)
	c.AccessToken = strings.TrimSpace(c.AccessToken)
	c.WebhookVerifyToken = strings.TrimSpace(c.WebhookVerifyToken)
	c.Mode = strings.ToLower(strings.TrimSpace(c.Mode))
	if c.Mode == "" {
		c.Mode = enums.WAModeRulesOnly
	}
	if c.WABAID != nil {
		trimmed := strings.TrimSpace(*c.WABAID)
		if trimmed == "" {
			c.WABAID = nil
		} else {
			c.WABAID = &trimmed
		}
	}
	if c.DisplayPhone != nil {
		trimmed := strings.TrimSpace(*c.DisplayPhone)
		if trimmed == "" {
			c.DisplayPhone = nil
		} else {
			c.DisplayPhone = &trimmed
		}
	}
	if c.AppSecret != nil {
		trimmed := strings.TrimSpace(*c.AppSecret)
		if trimmed == "" {
			c.AppSecret = nil
		} else {
			c.AppSecret = &trimmed
		}
	}
}

func (c WhatsAppChannel) Validate(hasExistingToken bool) error {
	if c.PhoneNumberID == "" || c.WebhookVerifyToken == "" {
		return ErrBadInput
	}
	if c.AccessToken == "" && !hasExistingToken {
		return ErrBadInput
	}
	if _, ok := enums.ValidWAModes[c.Mode]; !ok {
		return ErrInvalidWAMode
	}
	return nil
}

func (c WhatsAppChannel) MaskedAccessToken() string {
	return MaskAccessToken(c.AccessToken)
}

func MaskAccessToken(token string) string {
	t := strings.TrimSpace(token)
	if t == "" {
		return ""
	}
	if len(t) <= 4 {
		return "••••"
	}
	return "••••••••" + t[len(t)-4:]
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

// ======================== Multi-Channel & Session Window Rules ========================

func NormalizePhoneE164(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func NormalizeChannelType(channel string) string {
	c := strings.ToLower(strings.TrimSpace(channel))
	if _, ok := enums.ValidChannelTypes[c]; ok {
		return c
	}
	return enums.ChannelTypeWhatsApp
}

func ValidateConvStatus(status string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(status))
	if _, ok := enums.ValidConvStatuses[s]; !ok {
		return "", ErrInvalidConvStatus
	}
	return s, nil
}

func (f *ConversationFilter) Normalize() {
	f.Status = strings.ToLower(strings.TrimSpace(f.Status))
	if f.Status == "" {
		f.Status = enums.ConvStatusAll
	}
	f.ChannelType = strings.ToLower(strings.TrimSpace(f.ChannelType))
	if f.ChannelType == "" {
		f.ChannelType = enums.ChannelFilterAll
	}
	f.Query = strings.TrimSpace(f.Query)
}

// IsSessionWindowOpen reports whether Meta's 24-hour customer service window is still active.
func (c Conversation) IsSessionWindowOpen(now time.Time) bool {
	if c.LastInboundAt == nil {
		return false
	}
	elapsed := now.Sub(*c.LastInboundAt)
	return elapsed >= 0 && elapsed < time.Duration(enums.MetaSessionWindowHrs)*time.Hour
}

// SessionWindowExpiresAt returns the timestamp when the 24-hour window closes, or nil if unknown.
func (c Conversation) SessionWindowExpiresAt() *time.Time {
	if c.LastInboundAt == nil {
		return nil
	}
	exp := c.LastInboundAt.Add(time.Duration(enums.MetaSessionWindowHrs) * time.Hour)
	return &exp
}

func (c Conversation) CanSendFreeform(now time.Time) error {
	if !c.IsSessionWindowOpen(now) {
		return ErrSessionWindowClosed
	}
	return nil
}

// ======================== Media & Preview Helpers ========================

func ValidateMediaUpload(filename, contentType string, size int64) (string, string, error) {
	if size <= 0 {
		return "", "", ErrBadInput
	}
	cleanMime := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	msgType, ok := enums.AllowedInboxMediaTypes[cleanMime]
	if !ok {
		return "", "", ErrUnsupportedMediaType
	}
	var maxBytes int64
	switch msgType {
	case enums.MsgTypeImage:
		maxBytes = enums.MaxInboxImageBytes
	case enums.MsgTypeAudio:
		maxBytes = enums.MaxInboxAudioBytes
	case enums.MsgTypeVideo:
		maxBytes = enums.MaxInboxVideoBytes
	default:
		maxBytes = enums.MaxInboxDocumentBytes
	}
	if size > maxBytes {
		return "", "", ErrMediaTooLarge
	}
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	if ext == "" {
		ext = extensionForMime(cleanMime)
	}
	return msgType, ext, nil
}

func extensionForMime(mime string) string {
	switch mime {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "audio/ogg":
		return ".ogg"
	case "audio/mpeg":
		return ".mp3"
	case "audio/mp4":
		return ".m4a"
	case "audio/aac":
		return ".aac"
	case "audio/amr":
		return ".amr"
	case "application/pdf":
		return ".pdf"
	case "video/mp4":
		return ".mp4"
	default:
		return ".bin"
	}
}

func (m InboundWAMessage) DisplayBody() string {
	switch m.MessageType {
	case enums.MsgTypeImage:
		if strings.TrimSpace(m.Caption) != "" {
			return strings.TrimSpace(m.Caption)
		}
		return "[Imagen]"
	case enums.MsgTypeAudio:
		return "[Nota de voz]"
	case enums.MsgTypeDocument:
		if strings.TrimSpace(m.Caption) != "" {
			return strings.TrimSpace(m.Caption)
		}
		if strings.TrimSpace(m.MediaFilename) != "" {
			return "[Documento] " + strings.TrimSpace(m.MediaFilename)
		}
		return "[Documento]"
	case enums.MsgTypeVideo:
		if strings.TrimSpace(m.Caption) != "" {
			return strings.TrimSpace(m.Caption)
		}
		return "[Video]"
	case enums.MsgTypeSticker:
		return "[Sticker]"
	case enums.MsgTypeLocation:
		if m.Latitude != nil && m.Longitude != nil {
			url := fmt.Sprintf("https://maps.google.com/?q=%.6f,%.6f", *m.Latitude, *m.Longitude)
			if strings.TrimSpace(m.LocationName) != "" {
				return fmt.Sprintf("Ubicación: %s (%s)", strings.TrimSpace(m.LocationName), url)
			}
			return "Ubicación: " + url
		}
		return "[Ubicación]"
	default:
		return strings.TrimSpace(m.TextBody)
	}
}

// CombineInboundBodies merges consecutive unanswered inbound messages into a single AI prompt turn.
func (msgs Messages) CombineInboundBodies() string {
	parts := make([]string, 0, len(msgs))
	for _, m := range msgs {
		if m.Direction == enums.MsgDirectionInbound && strings.TrimSpace(m.Body) != "" {
			parts = append(parts, strings.TrimSpace(m.Body))
		}
	}
	return strings.Join(parts, "\n")
}

// ======================== Meta Webhook Security & Error Mapping ========================

// VerifyMetaSignature validates Meta's X-Hub-Signature-256 HMAC header against the raw request body.
func VerifyMetaSignature(rawBody []byte, headerSig, appSecret string) bool {
	if strings.TrimSpace(appSecret) == "" {
		// If no app secret is configured (dev mode), allow through.
		return true
	}
	sig := strings.TrimSpace(headerSig)
	if !strings.HasPrefix(sig, enums.MetaSignaturePrefix) {
		return false
	}
	gotHex := strings.TrimPrefix(sig, enums.MetaSignaturePrefix)
	gotMAC, err := hex.DecodeString(gotHex)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(rawBody)
	expected := mac.Sum(nil)
	return hmac.Equal(gotMAC, expected)
}

func NormalizeMetaDeliveryStatus(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := enums.ValidMsgStatuses[s]; ok {
		return s, true
	}
	return "", false
}

func MapMetaErrorCode(code int, fallback string) string {
	switch code {
	case 131047:
		return "Ventana de 24 horas expirada. Debes usar una plantilla aprobada para volver a escribir."
	case 131026:
		return "Mensaje no entregable (el número no tiene WhatsApp o bloqueó la cuenta)."
	case 131056:
		return "Límite temporal de envíos alcanzado para este destinatario. Intenta en unos minutos."
	case 190:
		return "Token de acceso de Meta inválido o expirado. Actualízalo en Conexión Meta Cloud API."
	case 131030:
		return "El número destinatario no está en la lista de números de prueba permitidos en Meta."
	default:
		if strings.TrimSpace(fallback) != "" {
			return strings.TrimSpace(fallback)
		}
		if code > 0 {
			return fmt.Sprintf("Error de Meta Cloud API (código %d)", code)
		}
		return "No se pudo entregar el mensaje."
	}
}

// ======================== Zero-Cost Deterministic Rule Engine ========================

// ResolveStorePublicURL returns the canonical storefront URL for outbound messages and AI links:
// 1) Active custom domain if configured (https://www.mitienda.com)
// 2) Fallback path on root domain (https://zerebro.app/store/<slug>), matching "Ver tienda pública".
func ResolveStorePublicURL(slug, rootDomain string, customDomains []CustomDomain) string {
	for _, d := range customDomains {
		if d.Status == enums.DomainStatusActive && strings.TrimSpace(d.Domain) != "" {
			return fmt.Sprintf("https://%s", strings.TrimSpace(d.Domain))
		}
	}
	cleanRoot := strings.TrimRight(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(rootDomain), "https://"), "http://"), "/")
	cleanSlug := strings.Trim(strings.TrimSpace(slug), "/")
	if cleanRoot == "" || cleanSlug == "" {
		return ""
	}
	return fmt.Sprintf("https://%s/store/%s", cleanRoot, cleanSlug)
}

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
