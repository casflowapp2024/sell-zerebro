# Esquema de Base de Datos — Zerebro (`PostgreSQL 16`)

Las migraciones viven embebidas en `apps/api/internal/adapter/storage/postgres/migrations/` y se aplican automáticamente al arrancar `apps/api` (`db.Migrate()`). Todas las llaves primarias usan `BIGINT GENERATED ALWAYS AS IDENTITY` y los campos categóricos usan `VARCHAR` + `CHECK` constraints.

---

## Diagrama Entidad-Relación

```mermaid
erDiagram
    USERS ||--o{ AUTH_SESSIONS : "tiene"
    USERS ||--o{ ORG_MEMBERS : "pertenece"
    ORGANIZATIONS ||--o{ ORG_MEMBERS : "tiene"
    ORGANIZATIONS ||--|| STOREFRONT_CONFIGS : "configura"
    ORGANIZATIONS ||--o{ CUSTOM_DOMAINS : "conecta"
    ORGANIZATIONS ||--o{ PRODUCT_CATEGORIES : "agrupa"
    ORGANIZATIONS ||--o{ PRODUCTS : "vende"
    PRODUCTS ||--|{ PRODUCT_VARIANTS : "tiene"
    PRODUCT_VARIANTS ||--|| VARIANT_STOCK : "controla"
    PRODUCT_VARIANTS ||--o{ STOCK_MOVEMENTS : "audita"
    PRODUCTS ||--o{ PRODUCT_MODIFIER_GROUPS : "ofrece"
    PRODUCT_MODIFIER_GROUPS ||--|{ PRODUCT_MODIFIERS : "contiene"
    ORGANIZATIONS ||--o{ DELIVERY_ZONES : "cubre"
    DELIVERY_ZONES ||--o{ DELIVERY_ZONE_ALIASES : "alias"
    ORGANIZATIONS ||--o{ CUSTOMERS : "atiende"
    CUSTOMERS ||--o{ ORDERS : "realiza"
    ORGANIZATIONS ||--o{ ORDERS : "recibe"
    ORDERS ||--|{ ORDER_ITEMS : "contiene"
    ORGANIZATIONS ||--o| WHATSAPP_CHANNELS : "conecta"
    ORGANIZATIONS ||--o{ WA_AUTOMATION_RULES : "automatiza"
    ORGANIZATIONS ||--o{ CONVERSATIONS : "gestiona"
    CONVERSATIONS ||--o{ MESSAGES : "registra"
```

---

## Catálogo de Migraciones y Tablas

### `000001_init` — Bootstrap
- Crea el schema `agent_checkpoints` reservado para `AsyncPostgresSaver` de LangGraph.

### `000002_auth_and_users` — Autenticación Nativa
- **`users`**: `id`, `email` (`UNIQUE`), `password_hash` (Argon2id), `full_name`, `phone`, `avatar_key`, `has_completed_onboarding`, timestamps.
- **`auth_sessions`**: `id`, `user_id`, `token_hash` (SHA-256 del refresh token, `UNIQUE`), `user_agent`, `ip_address`, `expires_at`, `revoked_at`.

### `000003_orgs_and_storefront` — Multi-Tenancy, Diseño y Dominios
- **`organizations`**: `id`, `slug` (`UNIQUE`), `name`, `business_category` (`restaurant | bakery | retail | digital_goods`), `description`, `logo_key`, `currency` (`COP`), `timezone` (`America/Bogota`), `is_active`, `created_by`.
- **`org_members`**: `id`, `org_id`, `user_id`, `role` (`owner | admin | staff`), `UNIQUE(org_id, user_id)`.
- **`storefront_configs`**: 1:1 con `organizations` (`org_id` PK). Guarda `theme_preset`, `colors JSONB`, `typography JSONB`, `hero JSONB`, `business_hours JSONB`, `fulfillment_modes JSONB`, `payment_methods JSONB`, `social_links JSONB`, `is_published`.
- **`custom_domains`**: `id`, `org_id`, `domain` (`UNIQUE`), `status` (`pending_dns | verifying | active | failed`), `verification_token`, `verified_at`.

### `000004_catalog_and_modifiers` — Catálogo, Inventario y Adiciones
- **`product_categories`**: categorías ordenables con soft-delete (`deleted_at`).
- **`products`**: `id`, `org_id`, `category_id`, `slug` (único por org activo), `name`, `description`, `image_key`, `product_type` (`physical | digital`), `digital_asset JSONB`, `is_active`, `is_featured`, `is_splittable` (mitad y mitad), `tags TEXT[]`, `promotion JSONB`, `position`, `deleted_at`.
- **`product_variants`**: `id`, `product_id`, `org_id`, `sku` (único por org), `label`, `attributes JSONB`, `price`, `original_price`, `image_key`, `is_active`, `position`, `deleted_at`.
- **`variant_stock`**: 1:1 con `product_variants` (`quantity`, `reserved`, `low_stock_threshold`, `track_inventory`).
- **`stock_movements`**: historial append-only de ajustes/ventas (`delta`, `reason`, `reference_id`, `notes`, `created_by`).
- **`product_modifier_groups`** & **`product_modifiers`**: grupos de adiciones/salsas/toppings (`min_select`, `max_select`, `is_required`) y opciones con `price_delta`.

### `000005_delivery_zones` — Zonas de Domicilio
- **`delivery_zones`**: `id`, `org_id`, `name`, `cost`, `min_order_amount`, `free_shipping_threshold`, `estimated_minutes`, `is_active`, `position`.
- **`delivery_zone_aliases`**: nombres alternativos por barrio (`zone_id`, `alias`) para matching difuso.

### `000006_customers_and_orders` — Clientes y Pedidos
- **`customers`**: `id`, `org_id`, `full_name`, `phone` (`UNIQUE(org_id, phone)`), `email`, `notes`.
- **`orders`**: `id`, `org_id`, `customer_id`, `public_code` (`ZRB-XXXXXXXX`, `UNIQUE`), `source` (`storefront | whatsapp_ai | whatsapp_manual | admin_pos`), `fulfillment_type` (`delivery | pickup | digital`), `delivery_zone_id`, `delivery_zone_name`, `delivery_address`, `delivery_details`, `scheduled_for`, `subtotal`, `delivery_cost`, `payment_fee`, `discount`, `total`, `status` (`pending | confirmed | preparing | ready | out_for_delivery | completed | cancelled`), `payment_method` (`transfer | cash | wompi`), `payment_status` (`unpaid | pending_verification | paid | rejected | refunded`), `payment_proof_key`, `gateway_reference`, `notes`.
- **`order_items`**: snapshot inmutable del pedido (`product_name`, `variant_label`, `unit_price`, `quantity`, `subtotal`, `selected_modifiers JSONB`, `notes`).

### `000007_whatsapp_native` — WhatsApp Business Directo
- **`whatsapp_channels`**: 1:1 con `organizations` (`phone_number_id UNIQUE`, `waba_id`, `display_phone`, `access_token`, `webhook_verify_token`, `mode`: `off | rules_only | hybrid | full_ai`, `welcome_message`, `out_of_hours_message`, `is_active`).
- **`wa_automation_rules`**: reglas determinísticas (`trigger_type`: `first_message | keyword`, `trigger_value`, `response_type`: `text | storefront_cta | handoff_human`, `response_text`, `priority`, `is_active`).
- **`conversations`**: `id`, `org_id`, `customer_phone` (`UNIQUE(org_id, customer_phone)`), `customer_name`, `is_human_takeover`, `last_message_preview`, `last_message_at`, `unread_count`.
- **`messages`**: `id`, `conversation_id`, `org_id`, `direction` (`inbound | outbound`), `sender_type` (`customer | rule | ai | human`), `body`, `wa_message_id`, `created_at`.
