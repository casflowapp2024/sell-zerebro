DROP INDEX IF EXISTS idx_messages_org_wa_msg_id;

ALTER TABLE messages
    DROP COLUMN IF EXISTS error_reason,
    DROP COLUMN IF EXISTS error_code,
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS caption,
    DROP COLUMN IF EXISTS media_filename,
    DROP COLUMN IF EXISTS media_mime,
    DROP COLUMN IF EXISTS media_key,
    DROP COLUMN IF EXISTS message_type,
    DROP COLUMN IF EXISTS channel_type;

DROP INDEX IF EXISTS idx_conversations_org_channel_last;
DROP INDEX IF EXISTS idx_conversations_org_status_last;

ALTER TABLE conversations
    DROP CONSTRAINT IF EXISTS uq_conversations_org_channel_contact;

ALTER TABLE conversations
    ADD CONSTRAINT conversations_org_id_customer_phone_key
        UNIQUE (org_id, customer_phone);

ALTER TABLE conversations
    DROP COLUMN IF EXISTS customer_id,
    DROP COLUMN IF EXISTS last_inbound_at,
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS external_contact_id,
    DROP COLUMN IF EXISTS channel_type;

ALTER TABLE whatsapp_channels
    DROP COLUMN IF EXISTS app_secret;
