CREATE TABLE IF NOT EXISTS customers (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    full_name VARCHAR(160) NOT NULL,
    phone VARCHAR(32) NOT NULL,
    email VARCHAR(255),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (org_id, phone)
);

CREATE INDEX IF NOT EXISTS idx_customers_org_id ON customers(org_id);

CREATE TABLE IF NOT EXISTS orders (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    customer_id BIGINT NOT NULL REFERENCES customers(id),
    public_code VARCHAR(24) NOT NULL UNIQUE,
    source VARCHAR(24) NOT NULL DEFAULT 'storefront'
        CHECK (source IN ('storefront', 'whatsapp_ai', 'whatsapp_manual', 'admin_pos')),
    fulfillment_type VARCHAR(16) NOT NULL DEFAULT 'delivery'
        CHECK (fulfillment_type IN ('delivery', 'pickup', 'digital')),
    delivery_zone_id BIGINT REFERENCES delivery_zones(id) ON DELETE SET NULL,
    delivery_zone_name VARCHAR(120),
    delivery_address TEXT,
    delivery_details TEXT,
    scheduled_for TIMESTAMPTZ,
    subtotal DECIMAL(12, 2) NOT NULL DEFAULT 0,
    delivery_cost DECIMAL(12, 2) NOT NULL DEFAULT 0,
    payment_fee DECIMAL(12, 2) NOT NULL DEFAULT 0,
    discount DECIMAL(12, 2) NOT NULL DEFAULT 0,
    total DECIMAL(12, 2) NOT NULL DEFAULT 0,
    status VARCHAR(24) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'confirmed', 'preparing', 'ready', 'out_for_delivery', 'completed', 'cancelled')),
    payment_method VARCHAR(24) NOT NULL DEFAULT 'transfer'
        CHECK (payment_method IN ('transfer', 'cash', 'wompi')),
    payment_status VARCHAR(24) NOT NULL DEFAULT 'unpaid'
        CHECK (payment_status IN ('unpaid', 'pending_verification', 'paid', 'rejected', 'refunded')),
    payment_proof_key TEXT,
    gateway_reference VARCHAR(120),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_orders_org_status ON orders(org_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_customer_id ON orders(customer_id);

CREATE TABLE IF NOT EXISTS order_items (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    product_id BIGINT REFERENCES products(id) ON DELETE SET NULL,
    variant_id BIGINT REFERENCES product_variants(id) ON DELETE SET NULL,
    product_name VARCHAR(180) NOT NULL,
    variant_label VARCHAR(120) NOT NULL,
    unit_price DECIMAL(12, 2) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    subtotal DECIMAL(12, 2) NOT NULL,
    selected_modifiers JSONB NOT NULL DEFAULT '[]'::jsonb,
    notes TEXT
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
