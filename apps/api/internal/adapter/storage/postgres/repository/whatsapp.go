package repository

import (
	"context"
	"errors"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type WhatsAppRepository struct {
	db *postgres.DB
}

func NewWhatsAppRepository(db *postgres.DB) *WhatsAppRepository {
	return &WhatsAppRepository{db: db}
}

func (r *WhatsAppRepository) UpsertChannel(ctx context.Context, ch *domain.WhatsAppChannel) (*domain.WhatsAppChannel, error) {
	q := `
INSERT INTO whatsapp_channels (
	org_id, phone_number_id, waba_id, display_phone, access_token,
	webhook_verify_token, mode, welcome_message, out_of_hours_message, is_active, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
ON CONFLICT (org_id) DO UPDATE SET
	phone_number_id = EXCLUDED.phone_number_id,
	waba_id = EXCLUDED.waba_id,
	display_phone = EXCLUDED.display_phone,
	access_token = EXCLUDED.access_token,
	webhook_verify_token = EXCLUDED.webhook_verify_token,
	mode = EXCLUDED.mode,
	welcome_message = EXCLUDED.welcome_message,
	out_of_hours_message = EXCLUDED.out_of_hours_message,
	is_active = EXCLUDED.is_active,
	updated_at = NOW()
RETURNING org_id, phone_number_id, waba_id, display_phone, access_token,
	webhook_verify_token, mode, welcome_message, out_of_hours_message, is_active, created_at, updated_at`

	return scanWAChannel(r.db.QueryRow(ctx, q,
		ch.OrgID, ch.PhoneNumberID, ch.WABAID, ch.DisplayPhone, ch.AccessToken,
		ch.WebhookVerifyToken, ch.Mode, ch.WelcomeMessage, ch.OutOfHoursMessage, ch.IsActive,
	))
}

func (r *WhatsAppRepository) GetChannelByOrgID(ctx context.Context, orgID int64) (*domain.WhatsAppChannel, error) {
	return r.getChannelWhere(ctx, sq.Eq{"org_id": orgID})
}

func (r *WhatsAppRepository) GetChannelByPhoneNumberID(ctx context.Context, phoneNumberID string) (*domain.WhatsAppChannel, error) {
	return r.getChannelWhere(ctx, sq.Eq{"phone_number_id": phoneNumberID})
}

func (r *WhatsAppRepository) getChannelWhere(ctx context.Context, where sq.Eq) (*domain.WhatsAppChannel, error) {
	query, args, err := r.db.QueryBuilder.
		Select("org_id", "phone_number_id", "waba_id", "display_phone", "access_token", "webhook_verify_token", "mode", "welcome_message", "out_of_hours_message", "is_active", "created_at", "updated_at").
		From("whatsapp_channels").
		Where(where).
		ToSql()
	if err != nil {
		return nil, err
	}
	ch, err := scanWAChannel(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrWhatsAppNotConfigured
	}
	return ch, err
}

func (r *WhatsAppRepository) VerifyWebhookTokenExists(ctx context.Context, verifyToken string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM whatsapp_channels WHERE webhook_verify_token = $1)", verifyToken).Scan(&exists)
	return exists, err
}

func (r *WhatsAppRepository) CreateRule(ctx context.Context, rule *domain.WAAutomationRule) (*domain.WAAutomationRule, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("wa_automation_rules").
		Columns("org_id", "name", "trigger_type", "trigger_value", "response_type", "response_text", "priority", "is_active").
		Values(rule.OrgID, rule.Name, rule.TriggerType, rule.TriggerValue, rule.ResponseType, rule.ResponseText, rule.Priority, rule.IsActive).
		Suffix("RETURNING id, org_id, name, trigger_type, trigger_value, response_type, response_text, priority, is_active, created_at").
		ToSql()
	if err != nil {
		return nil, err
	}
	return scanWARule(r.db.QueryRow(ctx, query, args...))
}

func (r *WhatsAppRepository) ListRules(ctx context.Context, orgID int64) (domain.WAAutomationRules, error) {
	query, args, err := r.db.QueryBuilder.
		Select("id", "org_id", "name", "trigger_type", "trigger_value", "response_type", "response_text", "priority", "is_active", "created_at").
		From("wa_automation_rules").
		Where(sq.Eq{"org_id": orgID}).
		OrderBy("priority ASC", "id ASC").
		ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(domain.WAAutomationRules, 0)
	for rows.Next() {
		item, err := scanWARule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *item)
	}
	return out, rows.Err()
}

func (r *WhatsAppRepository) DeleteRule(ctx context.Context, orgID, ruleID int64) error {
	_, err := r.db.Exec(ctx, "DELETE FROM wa_automation_rules WHERE id = $1 AND org_id = $2", ruleID, orgID)
	return err
}

func (r *WhatsAppRepository) UpsertConversation(ctx context.Context, orgID int64, phone, name, preview string, incrementUnread bool) (*domain.Conversation, bool, error) {
	unreadDelta := 0
	if incrementUnread {
		unreadDelta = 1
	}

	q := `
INSERT INTO conversations (org_id, customer_phone, customer_name, last_message_preview, last_message_at, unread_count)
VALUES ($1, $2, $3, $4, NOW(), $5)
ON CONFLICT (org_id, customer_phone) DO UPDATE SET
	customer_name = CASE WHEN EXCLUDED.customer_name <> '' THEN EXCLUDED.customer_name ELSE conversations.customer_name END,
	last_message_preview = EXCLUDED.last_message_preview,
	last_message_at = NOW(),
	unread_count = conversations.unread_count + $5
RETURNING id, org_id, customer_phone, customer_name, is_human_takeover, last_message_preview, last_message_at, unread_count, created_at, (xmax = 0) AS inserted`

	var c domain.Conversation
	var inserted bool
	err := r.db.QueryRow(ctx, q, orgID, phone, name, preview, unreadDelta).Scan(
		&c.ID, &c.OrgID, &c.CustomerPhone, &c.CustomerName, &c.IsHumanTakeover,
		&c.LastMessagePreview, &c.LastMessageAt, &c.UnreadCount, &c.CreatedAt, &inserted,
	)
	if err != nil {
		return nil, false, err
	}
	return &c, inserted, nil
}

func (r *WhatsAppRepository) ListConversations(ctx context.Context, orgID int64) (domain.Conversations, error) {
	query, args, err := r.db.QueryBuilder.
		Select("id", "org_id", "customer_phone", "customer_name", "is_human_takeover", "last_message_preview", "last_message_at", "unread_count", "created_at").
		From("conversations").
		Where(sq.Eq{"org_id": orgID}).
		OrderBy("last_message_at DESC").
		Limit(100).
		ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(domain.Conversations, 0)
	for rows.Next() {
		var c domain.Conversation
		if err := rows.Scan(
			&c.ID, &c.OrgID, &c.CustomerPhone, &c.CustomerName, &c.IsHumanTakeover,
			&c.LastMessagePreview, &c.LastMessageAt, &c.UnreadCount, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *WhatsAppRepository) GetConversationByID(ctx context.Context, orgID, convID int64) (*domain.Conversation, error) {
	var c domain.Conversation
	err := r.db.QueryRow(ctx, `
		SELECT id, org_id, customer_phone, customer_name, is_human_takeover, last_message_preview, last_message_at, unread_count, created_at
		FROM conversations WHERE id = $1 AND org_id = $2
	`, convID, orgID).Scan(
		&c.ID, &c.OrgID, &c.CustomerPhone, &c.CustomerName, &c.IsHumanTakeover,
		&c.LastMessagePreview, &c.LastMessageAt, &c.UnreadCount, &c.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrConversationNotFound
	}
	return &c, err
}

func (r *WhatsAppRepository) SetHumanTakeover(ctx context.Context, orgID, convID int64, takeover bool) (*domain.Conversation, error) {
	var c domain.Conversation
	err := r.db.QueryRow(ctx, `
		UPDATE conversations SET is_human_takeover = $1 WHERE id = $2 AND org_id = $3
		RETURNING id, org_id, customer_phone, customer_name, is_human_takeover, last_message_preview, last_message_at, unread_count, created_at
	`, takeover, convID, orgID).Scan(
		&c.ID, &c.OrgID, &c.CustomerPhone, &c.CustomerName, &c.IsHumanTakeover,
		&c.LastMessagePreview, &c.LastMessageAt, &c.UnreadCount, &c.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrConversationNotFound
	}
	return &c, err
}

func (r *WhatsAppRepository) MarkConversationRead(ctx context.Context, orgID, convID int64) error {
	_, err := r.db.Exec(ctx, "UPDATE conversations SET unread_count = 0 WHERE id = $1 AND org_id = $2", convID, orgID)
	return err
}

func (r *WhatsAppRepository) InsertMessage(ctx context.Context, msg *domain.Message) (*domain.Message, error) {
	var out domain.Message
	err := r.db.QueryRow(ctx, `
		INSERT INTO messages (conversation_id, org_id, direction, sender_type, body, wa_message_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, conversation_id, org_id, direction, sender_type, body, wa_message_id, created_at
	`, msg.ConversationID, msg.OrgID, msg.Direction, msg.SenderType, msg.Body, msg.WAMessageID).Scan(
		&out.ID, &out.ConversationID, &out.OrgID, &out.Direction, &out.SenderType, &out.Body, &out.WAMessageID, &out.CreatedAt,
	)
	return &out, err
}

func (r *WhatsAppRepository) ListMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, org_id, direction, sender_type, body, wa_message_id, created_at
		FROM messages WHERE conversation_id = $1 AND org_id = $2
		ORDER BY created_at ASC
		LIMIT 200
	`, convID, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(domain.Messages, 0)
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.OrgID, &m.Direction, &m.SenderType, &m.Body, &m.WAMessageID, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func scanWAChannel(row pgx.Row) (*domain.WhatsAppChannel, error) {
	var ch domain.WhatsAppChannel
	if err := row.Scan(
		&ch.OrgID, &ch.PhoneNumberID, &ch.WABAID, &ch.DisplayPhone, &ch.AccessToken,
		&ch.WebhookVerifyToken, &ch.Mode, &ch.WelcomeMessage, &ch.OutOfHoursMessage,
		&ch.IsActive, &ch.CreatedAt, &ch.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &ch, nil
}

func scanWARule(row pgx.Row) (*domain.WAAutomationRule, error) {
	var r domain.WAAutomationRule
	if err := row.Scan(
		&r.ID, &r.OrgID, &r.Name, &r.TriggerType, &r.TriggerValue,
		&r.ResponseType, &r.ResponseText, &r.Priority, &r.IsActive, &r.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &r, nil
}
