CREATE TABLE IF NOT EXISTS whatsapp_channels (
    org_id BIGINT PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    phone_number_id VARCHAR(64) NOT NULL UNIQUE,
    waba_id VARCHAR(64),
    display_phone VARCHAR(32),
    access_token TEXT NOT NULL,
    webhook_verify_token VARCHAR(128) NOT NULL,
    mode VARCHAR(24) NOT NULL DEFAULT 'rules_only'
        CHECK (mode IN ('off', 'rules_only', 'hybrid', 'full_ai')),
    welcome_message TEXT NOT NULL DEFAULT '¡Hola! Bienvenido a nuestra tienda. Aquí puedes ver nuestro menú y hacer tu pedido en segundos:',
    out_of_hours_message TEXT NOT NULL DEFAULT '¡Hola! En este momento estamos fuera de horario de atención. Apenas abramos te responderemos.',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS wa_automation_rules (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    trigger_type VARCHAR(24) NOT NULL
        CHECK (trigger_type IN ('first_message', 'keyword')),
    trigger_value VARCHAR(160) NOT NULL DEFAULT '',
    response_type VARCHAR(24) NOT NULL DEFAULT 'text'
        CHECK (response_type IN ('text', 'storefront_cta', 'handoff_human')),
    response_text TEXT NOT NULL,
    priority INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wa_rules_org_id ON wa_automation_rules(org_id);

CREATE TABLE IF NOT EXISTS conversations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    customer_phone VARCHAR(32) NOT NULL,
    customer_name VARCHAR(160) NOT NULL DEFAULT '',
    is_human_takeover BOOLEAN NOT NULL DEFAULT FALSE,
    last_message_preview TEXT NOT NULL DEFAULT '',
    last_message_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    unread_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (org_id, customer_phone)
);

CREATE INDEX IF NOT EXISTS idx_conversations_org_last ON conversations(org_id, last_message_at DESC);

CREATE TABLE IF NOT EXISTS messages (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    conversation_id BIGINT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    direction VARCHAR(16) NOT NULL CHECK (direction IN ('inbound', 'outbound')),
    sender_type VARCHAR(16) NOT NULL CHECK (sender_type IN ('customer', 'rule', 'ai', 'human')),
    body TEXT NOT NULL,
    wa_message_id VARCHAR(128),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_messages_conversation_id ON messages(conversation_id, created_at ASC);
