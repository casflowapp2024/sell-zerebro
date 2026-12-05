CREATE TABLE IF NOT EXISTS delivery_zones (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    cost DECIMAL(12, 2) NOT NULL DEFAULT 0 CHECK (cost >= 0),
    min_order_amount DECIMAL(12, 2) CHECK (min_order_amount IS NULL OR min_order_amount >= 0),
    free_shipping_threshold DECIMAL(12, 2) CHECK (free_shipping_threshold IS NULL OR free_shipping_threshold >= 0),
    estimated_minutes INT CHECK (estimated_minutes IS NULL OR estimated_minutes > 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    position INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_delivery_zones_org_id ON delivery_zones(org_id);

CREATE TABLE IF NOT EXISTS delivery_zone_aliases (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    zone_id BIGINT NOT NULL REFERENCES delivery_zones(id) ON DELETE CASCADE,
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    alias VARCHAR(120) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_delivery_zone_aliases_zone_id ON delivery_zone_aliases(zone_id);
CREATE INDEX IF NOT EXISTS idx_delivery_zone_aliases_org_id ON delivery_zone_aliases(org_id);
