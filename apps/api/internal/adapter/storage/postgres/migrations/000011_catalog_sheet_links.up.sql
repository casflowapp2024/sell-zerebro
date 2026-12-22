CREATE TABLE IF NOT EXISTS catalog_sheet_links (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id         BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    entity         VARCHAR(20) NOT NULL CHECK (entity IN ('products', 'categories', 'zones')),
    sheet_url      TEXT NOT NULL,
    sheet_id       VARCHAR(120) NOT NULL,
    gid            VARCHAR(40) NOT NULL DEFAULT '0',
    last_synced_at TIMESTAMPTZ,
    last_row_count INTEGER,
    last_error     TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (org_id, entity)
);
