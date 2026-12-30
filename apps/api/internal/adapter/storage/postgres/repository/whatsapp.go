package repository

import (
	"context"
	"errors"
	"strings"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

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
	org_id, phone_number_id, waba_id, display_phone, access_token, app_secret,
	webhook_verify_token, mode, welcome_message, out_of_hours_message, is_active, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
ON CONFLICT (org_id) DO UPDATE SET
	phone_number_id = EXCLUDED.phone_number_id,
	waba_id = EXCLUDED.waba_id,
	display_phone = EXCLUDED.display_phone,
	access_token = EXCLUDED.access_token,
	app_secret = COALESCE(EXCLUDED.app_secret, whatsapp_channels.app_secret),
	webhook_verify_token = EXCLUDED.webhook_verify_token,
	mode = EXCLUDED.mode,
	welcome_message = EXCLUDED.welcome_message,
	out_of_hours_message = EXCLUDED.out_of_hours_message,
	is_active = EXCLUDED.is_active,
	updated_at = NOW()
RETURNING org_id, phone_number_id, waba_id, display_phone, access_token, app_secret,
	webhook_verify_token, mode, welcome_message, out_of_hours_message, is_active, created_at, updated_at`

	return scanWAChannel(r.db.QueryRow(ctx, q,
		ch.OrgID, ch.PhoneNumberID, ch.WABAID, ch.DisplayPhone, ch.AccessToken, ch.AppSecret,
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
		Select("org_id", "phone_number_id", "waba_id", "display_phone", "access_token", "app_secret", "webhook_verify_token", "mode", "welcome_message", "out_of_hours_message", "is_active", "created_at", "updated_at").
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

func (r *WhatsAppRepository) UpsertConversation(ctx context.Context, orgID int64, channelType, externalContactID, phone, name, preview string, isInbound bool) (*domain.Conversation, bool, error) {
	unreadDelta := 0
	if isInbound {
		unreadDelta = 1
	}

	q := `
WITH prev AS (
	SELECT status FROM conversations
	WHERE org_id = $1 AND channel_type = $2::text AND external_contact_id = $3::text
),
upserted AS (
	INSERT INTO conversations (
		org_id, channel_type, external_contact_id, customer_phone, customer_name,
		customer_id, status, last_message_preview, last_message_at, last_inbound_at, unread_count
	) VALUES (
		$1, $2::text, $3::text, $4::text, $5,
		(SELECT id FROM customers
		 WHERE org_id = $1 AND (
		   regexp_replace(phone, '\D', '', 'g') = $4::text
		   OR (
		     length(regexp_replace(phone, '\D', '', 'g')) = 10
		     AND length($4::text) >= 10
		     AND regexp_replace(phone, '\D', '', 'g') = right($4::text, 10)
		   )
		 )
		 ORDER BY id DESC LIMIT 1),
		'open', $6, NOW(), CASE WHEN $7::boolean THEN NOW() ELSE NULL END, $8::int
	)
	ON CONFLICT (org_id, channel_type, external_contact_id) DO UPDATE SET
		customer_name = CASE WHEN EXCLUDED.customer_name <> '' THEN EXCLUDED.customer_name ELSE conversations.customer_name END,
		customer_id = COALESCE(conversations.customer_id, EXCLUDED.customer_id),
		status = CASE WHEN $7::boolean AND conversations.status = 'resolved' THEN 'open' ELSE conversations.status END,
		last_message_preview = EXCLUDED.last_message_preview,
		last_message_at = NOW(),
		last_inbound_at = CASE WHEN $7::boolean THEN NOW() ELSE conversations.last_inbound_at END,
		unread_count = conversations.unread_count + $8::int
	RETURNING id, org_id, channel_type, external_contact_id, customer_phone, customer_name, customer_id,
		status, is_human_takeover, last_message_preview, last_message_at, last_inbound_at, unread_count, created_at, (xmax = 0) AS inserted
)
SELECT u.id, u.org_id, u.channel_type, u.external_contact_id, u.customer_phone, u.customer_name, u.customer_id,
	u.status, u.is_human_takeover, u.last_message_preview, u.last_message_at, u.last_inbound_at, u.unread_count, u.created_at,
	(u.inserted OR COALESCE((SELECT status = 'resolved' FROM prev), FALSE)) AS is_new_session
FROM upserted u`

	var c domain.Conversation
	var inserted bool
	err := r.db.QueryRow(ctx, q, orgID, channelType, externalContactID, phone, name, preview, isInbound, unreadDelta).Scan(
		&c.ID, &c.OrgID, &c.ChannelType, &c.ExternalContactID, &c.CustomerPhone, &c.CustomerName, &c.CustomerID,
		&c.Status, &c.IsHumanTakeover, &c.LastMessagePreview, &c.LastMessageAt, &c.LastInboundAt, &c.UnreadCount, &c.CreatedAt, &inserted,
	)
	if err != nil {
		return nil, false, err
	}
	return &c, inserted, nil
}

func (r *WhatsAppRepository) ListConversations(ctx context.Context, orgID int64, filter domain.ConversationFilter) (domain.Conversations, error) {
	b := r.db.QueryBuilder.
		Select("id", "org_id", "channel_type", "external_contact_id", "customer_phone", "customer_name", "customer_id", "status", "is_human_takeover", "last_message_preview", "last_message_at", "last_inbound_at", "unread_count", "created_at").
		From("conversations").
		Where(sq.Eq{"org_id": orgID})

	if filter.Status != "" && filter.Status != enums.ConvStatusAll {
		b = b.Where(sq.Eq{"status": filter.Status})
	}
	if filter.ChannelType != "" && filter.ChannelType != enums.ChannelFilterAll {
		b = b.Where(sq.Eq{"channel_type": filter.ChannelType})
	}
	if filter.Query != "" {
		like := "%" + strings.ToLower(filter.Query) + "%"
		b = b.Where(sq.Or{
			sq.Expr("LOWER(customer_name) LIKE ?", like),
			sq.Expr("LOWER(customer_phone) LIKE ?", like),
			sq.Expr("LOWER(last_message_preview) LIKE ?", like),
		})
	}

	query, args, err := b.OrderBy("last_message_at DESC").Limit(100).ToSql()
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
		c, err := scanConversation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *WhatsAppRepository) GetConversationByID(ctx context.Context, orgID, convID int64) (*domain.Conversation, error) {
	c, err := scanConversation(r.db.QueryRow(ctx, `
		SELECT id, org_id, channel_type, external_contact_id, customer_phone, customer_name, customer_id,
			status, is_human_takeover, last_message_preview, last_message_at, last_inbound_at, unread_count, created_at
		FROM conversations WHERE id = $1 AND org_id = $2
	`, convID, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrConversationNotFound
	}
	return c, err
}

func (r *WhatsAppRepository) SetHumanTakeover(ctx context.Context, orgID, convID int64, takeover bool) (*domain.Conversation, error) {
	c, err := scanConversation(r.db.QueryRow(ctx, `
		UPDATE conversations SET is_human_takeover = $1 WHERE id = $2 AND org_id = $3
		RETURNING id, org_id, channel_type, external_contact_id, customer_phone, customer_name, customer_id,
			status, is_human_takeover, last_message_preview, last_message_at, last_inbound_at, unread_count, created_at
	`, takeover, convID, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrConversationNotFound
	}
	return c, err
}

func (r *WhatsAppRepository) SetConversationStatus(ctx context.Context, orgID, convID int64, status string) (*domain.Conversation, error) {
	c, err := scanConversation(r.db.QueryRow(ctx, `
		UPDATE conversations
		SET status = $1::text,
			is_human_takeover = CASE WHEN $1::text = 'resolved' THEN FALSE ELSE is_human_takeover END
		WHERE id = $2 AND org_id = $3
		RETURNING id, org_id, channel_type, external_contact_id, customer_phone, customer_name, customer_id,
			status, is_human_takeover, last_message_preview, last_message_at, last_inbound_at, unread_count, created_at
	`, status, convID, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrConversationNotFound
	}
	return c, err
}

func (r *WhatsAppRepository) MarkConversationRead(ctx context.Context, orgID, convID int64) error {
	_, err := r.db.Exec(ctx, "UPDATE conversations SET unread_count = 0 WHERE id = $1 AND org_id = $2", convID, orgID)
	return err
}

// InsertMessage inserts a message idempotently (deduplicating on (org_id, wa_message_id) when non-null).
// Returns (message, inserted=false, nil) if a duplicate wa_message_id already existed.
func (r *WhatsAppRepository) InsertMessage(ctx context.Context, msg *domain.Message) (*domain.Message, bool, error) {
	chType := domain.NormalizeChannelType(msg.ChannelType)
	msgType := msg.MessageType
	if msgType == "" {
		msgType = enums.MsgTypeText
	}
	status := msg.Status
	if status == "" {
		status = enums.MsgStatusSent
	}

	out, err := scanMessage(r.db.QueryRow(ctx, `
		INSERT INTO messages (
			conversation_id, org_id, channel_type, direction, sender_type, message_type,
			body, media_key, media_mime, media_filename, caption, status, error_code, error_reason, wa_message_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (org_id, wa_message_id) WHERE wa_message_id IS NOT NULL DO NOTHING
		RETURNING id, conversation_id, org_id, channel_type, direction, sender_type, message_type,
			body, media_key, media_mime, media_filename, caption, status, error_code, error_reason, wa_message_id, created_at
	`, msg.ConversationID, msg.OrgID, chType, msg.Direction, msg.SenderType, msgType,
		msg.Body, msg.MediaKey, msg.MediaMime, msg.MediaFilename, msg.Caption, status, msg.ErrorCode, msg.ErrorReason, msg.WAMessageID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return out, true, nil
}

func (r *WhatsAppRepository) ListMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, org_id, channel_type, direction, sender_type, message_type,
			body, media_key, media_mime, media_filename, caption, status, error_code, error_reason, wa_message_id, created_at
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
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// ListPendingInboundMessages returns inbound messages sent after the latest outbound message in a conversation.
func (r *WhatsAppRepository) ListPendingInboundMessages(ctx context.Context, orgID, convID int64) (domain.Messages, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, conversation_id, org_id, channel_type, direction, sender_type, message_type,
			body, media_key, media_mime, media_filename, caption, status, error_code, error_reason, wa_message_id, created_at
		FROM messages
		WHERE conversation_id = $1 AND org_id = $2 AND direction = 'inbound'
			AND id > COALESCE((
				SELECT MAX(id) FROM messages
				WHERE conversation_id = $1 AND org_id = $2 AND direction = 'outbound'
			), 0)
		ORDER BY created_at ASC
		LIMIT 20
	`, convID, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(domain.Messages, 0)
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (r *WhatsAppRepository) UpdateMessageStatusByWAID(ctx context.Context, orgID int64, waMessageID, status string, errorCode, errorReason *string) (*domain.Message, error) {
	m, err := scanMessage(r.db.QueryRow(ctx, `
		UPDATE messages
		SET status = $1,
			error_code = COALESCE($2, error_code),
			error_reason = COALESCE($3, error_reason)
		WHERE org_id = $4 AND wa_message_id = $5
		RETURNING id, conversation_id, org_id, channel_type, direction, sender_type, message_type,
			body, media_key, media_mime, media_filename, caption, status, error_code, error_reason, wa_message_id, created_at
	`, status, errorCode, errorReason, orgID, waMessageID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return m, err
}

func (r *WhatsAppRepository) GetCustomerContextByPhone(ctx context.Context, orgID int64, normalizedPhone string) (*domain.Customer, domain.Orders, error) {
	if normalizedPhone == "" {
		return nil, nil, nil
	}
	var cust domain.Customer
	err := r.db.QueryRow(ctx, `
		SELECT id, org_id, full_name, phone, email, notes, created_at, updated_at
		FROM customers
		WHERE org_id = $1 AND (
			regexp_replace(phone, '\D', '', 'g') = $2::text
			OR (
				length(regexp_replace(phone, '\D', '', 'g')) = 10
				AND length($2::text) >= 10
				AND regexp_replace(phone, '\D', '', 'g') = right($2::text, 10)
			)
		)
		ORDER BY id DESC
		LIMIT 1
	`, orgID, normalizedPhone).Scan(
		&cust.ID, &cust.OrgID, &cust.FullName, &cust.Phone, &cust.Email, &cust.Notes, &cust.CreatedAt, &cust.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, make(domain.Orders, 0), nil
	}
	if err != nil {
		return nil, nil, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT o.id, o.org_id, o.customer_id, o.public_code, o.source, o.fulfillment_type,
			o.delivery_zone_id, o.delivery_zone_name, o.delivery_address, o.delivery_details,
			o.scheduled_for, o.subtotal, o.delivery_cost, o.payment_fee, o.discount, o.total,
			o.status, o.payment_method, o.payment_status, o.payment_proof_key, o.gateway_reference,
			o.notes, o.created_at, o.updated_at
		FROM orders o
		INNER JOIN customers c ON c.id = o.customer_id
		WHERE o.org_id = $1 AND (
			regexp_replace(c.phone, '\D', '', 'g') = $2::text
			OR (
				length(regexp_replace(c.phone, '\D', '', 'g')) = 10
				AND length($2::text) >= 10
				AND regexp_replace(c.phone, '\D', '', 'g') = right($2::text, 10)
			)
		)
		ORDER BY o.created_at DESC
		LIMIT 10
	`, orgID, normalizedPhone)
	if err != nil {
		return &cust, nil, err
	}
	defer rows.Close()

	orders := make(domain.Orders, 0)
	for rows.Next() {
		var o domain.Order
		if err := rows.Scan(
			&o.ID, &o.OrgID, &o.CustomerID, &o.PublicCode, &o.Source, &o.FulfillmentType,
			&o.DeliveryZoneID, &o.DeliveryZoneName, &o.DeliveryAddress, &o.DeliveryDetails,
			&o.ScheduledFor, &o.Subtotal, &o.DeliveryCost, &o.PaymentFee, &o.Discount, &o.Total,
			&o.Status, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentProofKey, &o.GatewayReference,
			&o.Notes, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return &cust, nil, err
		}
		orders = append(orders, o)
	}
	return &cust, orders, rows.Err()
}

func scanWAChannel(row pgx.Row) (*domain.WhatsAppChannel, error) {
	var ch domain.WhatsAppChannel
	if err := row.Scan(
		&ch.OrgID, &ch.PhoneNumberID, &ch.WABAID, &ch.DisplayPhone, &ch.AccessToken, &ch.AppSecret,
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

func scanConversation(row pgx.Row) (*domain.Conversation, error) {
	var c domain.Conversation
	if err := row.Scan(
		&c.ID, &c.OrgID, &c.ChannelType, &c.ExternalContactID, &c.CustomerPhone, &c.CustomerName, &c.CustomerID,
		&c.Status, &c.IsHumanTakeover, &c.LastMessagePreview, &c.LastMessageAt, &c.LastInboundAt, &c.UnreadCount, &c.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &c, nil
}

func scanMessage(row pgx.Row) (*domain.Message, error) {
	var m domain.Message
	if err := row.Scan(
		&m.ID, &m.ConversationID, &m.OrgID, &m.ChannelType, &m.Direction, &m.SenderType, &m.MessageType,
		&m.Body, &m.MediaKey, &m.MediaMime, &m.MediaFilename, &m.Caption, &m.Status, &m.ErrorCode, &m.ErrorReason, &m.WAMessageID, &m.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &m, nil
}
