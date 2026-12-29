-- Multi-channel inbox (WhatsApp today, Instagram DM ready) + media + delivery statuses + 24h session window

ALTER TABLE whatsapp_channels
    ADD COLUMN IF NOT EXISTS app_secret TEXT;

ALTER TABLE conversations
    ADD COLUMN IF NOT EXISTS channel_type VARCHAR(24) NOT NULL DEFAULT 'whatsapp'
        CHECK (channel_type IN ('whatsapp', 'instagram')),
    ADD COLUMN IF NOT EXISTS external_contact_id VARCHAR(128),
    ADD COLUMN IF NOT EXISTS status VARCHAR(24) NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'pending', 'resolved')),
    ADD COLUMN IF NOT EXISTS last_inbound_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS customer_id BIGINT REFERENCES customers(id) ON DELETE SET NULL;

UPDATE conversations
SET external_contact_id = customer_phone
WHERE external_contact_id IS NULL;

UPDATE conversations
SET last_inbound_at = last_message_at
WHERE last_inbound_at IS NULL;

ALTER TABLE conversations
    ALTER COLUMN external_contact_id SET NOT NULL;

ALTER TABLE conversations
    DROP CONSTRAINT IF EXISTS conversations_org_id_customer_phone_key;

ALTER TABLE conversations
    ADD CONSTRAINT uq_conversations_org_channel_contact
        UNIQUE (org_id, channel_type, external_contact_id);

CREATE INDEX IF NOT EXISTS idx_conversations_org_status_last
    ON conversations (org_id, status, last_message_at DESC);

CREATE INDEX IF NOT EXISTS idx_conversations_org_channel_last
    ON conversations (org_id, channel_type, last_message_at DESC);

ALTER TABLE messages
    ADD COLUMN IF NOT EXISTS channel_type VARCHAR(24) NOT NULL DEFAULT 'whatsapp'
        CHECK (channel_type IN ('whatsapp', 'instagram')),
    ADD COLUMN IF NOT EXISTS message_type VARCHAR(24) NOT NULL DEFAULT 'text'
        CHECK (message_type IN ('text', 'image', 'audio', 'document', 'video', 'location', 'sticker', 'template', 'system')),
    ADD COLUMN IF NOT EXISTS media_key TEXT,
    ADD COLUMN IF NOT EXISTS media_mime VARCHAR(120),
    ADD COLUMN IF NOT EXISTS media_filename VARCHAR(255),
    ADD COLUMN IF NOT EXISTS caption TEXT,
    ADD COLUMN IF NOT EXISTS status VARCHAR(24) NOT NULL DEFAULT 'sent'
        CHECK (status IN ('sending', 'sent', 'delivered', 'read', 'failed')),
    ADD COLUMN IF NOT EXISTS error_code VARCHAR(32),
    ADD COLUMN IF NOT EXISTS error_reason TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_messages_org_wa_msg_id
    ON messages (org_id, wa_message_id)
    WHERE wa_message_id IS NOT NULL;
