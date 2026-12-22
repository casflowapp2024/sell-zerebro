export type BusinessCategory = "restaurant" | "bakery" | "retail" | "digital_goods";
export type ThemePreset = "artisan" | "modern" | "editorial" | "minimal";
export type HeroDividerStyle = "wave" | "none";
export type LayoutSectionId =
  | "hero"
  | "search"
  | "featured"
  | "categories"
  | "catalog"
  | "hours"
  | "social";
export type LayoutSectionSize = "compact" | "normal" | "large";

export interface User {
  id: number;
  email: string;
  full_name: string;
  phone?: string | null;
  has_completed_onboarding: boolean;
  created_at: string;
}

export interface Organization {
  id: number;
  slug: string;
  name: string;
  business_category: BusinessCategory;
  description?: string | null;
  logo_key?: string | null;
  logo_url?: string | null;
  currency: string;
  timezone: string;
  is_active: boolean;
  role?: string;
  created_at: string;
  updated_at: string;
}

export interface StorefrontColors {
  primary: string;
  accent: string;
  bg: string;
  surface: string;
  ink: string;
}

export interface StorefrontTypography {
  display_font: string;
  body_font: string;
}

export interface StorefrontHero {
  kicker: string;
  headline: string;
  subheadline: string;
  banner_key?: string;
  banner_url?: string;
  divider_style: HeroDividerStyle;
}

export interface TimeRange {
  open_time: string;
  close_time: string;
}

export interface BusinessHour {
  weekday: string;
  is_open: boolean;
  // Kept for backward compatibility with configs saved before split shifts existed.
  // The dashboard editor and public storefront should read `ranges` instead.
  open_time: string;
  close_time: string;
  ranges?: TimeRange[];
}

export interface FulfillmentModes {
  delivery_enabled: boolean;
  pickup_enabled: boolean;
  pickup_address?: string;
  digital_enabled: boolean;
  scheduled_enabled: boolean;
}

export interface TransferAccount {
  bank_name: string;
  account_type?: string;
  account_number: string;
  account_holder: string;
}

export interface PaymentMethods {
  transfer_enabled: boolean;
  transfer_require_proof: boolean;
  transfer_accounts: TransferAccount[];
  cash_enabled: boolean;
  wompi_enabled: boolean;
  wompi_public_key?: string;
  wompi_surcharge_percent: number;
}

export interface SocialLinks {
  whatsapp?: string;
  instagram?: string;
  facebook?: string;
  tiktok?: string;
}

export interface LayoutSection {
  id: LayoutSectionId;
  visible: boolean;
  size: LayoutSectionSize;
}

export interface StorefrontLayout {
  sections: LayoutSection[];
}

export interface StorefrontConfig {
  org_id?: number;
  theme_preset: ThemePreset;
  colors: StorefrontColors;
  typography: StorefrontTypography;
  hero: StorefrontHero;
  business_hours: BusinessHour[];
  fulfillment_modes: FulfillmentModes;
  payment_methods: PaymentMethods;
  social_links: SocialLinks;
  layout: StorefrontLayout;
  is_published: boolean;
  updated_at?: string;
}

export interface PublicStorefront {
  organization: Organization;
  config: StorefrontConfig;
  is_open_now: boolean;
  next_opening_at?: string | null;
}

/** Served at GET /public/stores/:slug instead of PublicStorefront once the owner
 * unpublishes the store: just enough branding for a maintenance page. */
export interface StorefrontMaintenanceInfo {
  is_published: false;
  organization_name: string;
  logo_url?: string | null;
  colors: StorefrontColors;
  social_links: SocialLinks;
}

export type ProductType = "physical" | "digital";

export interface ProductCategory {
  id?: number;
  name: string;
  description?: string | null;
  position: number;
  is_active: boolean;
}

export interface ProductPromotion {
  enabled: boolean;
  discount_type?: "percentage" | "fixed";
  discount_value?: number;
  schedule_type?: "permanent" | "scheduled";
  days?: string[];
  months?: number[];
}

export interface DigitalAsset {
  download_url?: string;
  delivery_instructions?: string;
  auto_deliver_on_paid: boolean;
}

export interface ProductVariant {
  id?: number;
  sku?: string | null;
  label: string;
  attributes?: Record<string, string>;
  price: number;
  original_price?: number | null;
  image_key?: string | null;
  is_active: boolean;
  quantity: number;
  reserved?: number;
  low_stock_threshold: number;
  track_inventory: boolean;
  // Public-read-only: resolved server-side from the parent product's promotion.
  // Absent/undefined when there is no active discount right now.
  effective_price?: number;
  promo_label?: string;
}

export interface ProductModifier {
  id?: number;
  name: string;
  price_delta: number;
  is_active: boolean;
}

export interface ModifierGroup {
  id?: number;
  name: string;
  min_select: number;
  max_select: number;
  is_required: boolean;
  modifiers: ProductModifier[];
}

export interface Product {
  id?: number;
  category_id?: number | null;
  category_name?: string;
  slug?: string;
  name: string;
  description?: string | null;
  image_key?: string | null;
  image_url?: string | null;
  product_type: ProductType;
  digital_asset: DigitalAsset;
  is_active: boolean;
  is_featured: boolean;
  is_splittable: boolean;
  tags: string[];
  promotion: ProductPromotion;
  position: number;
  variants: ProductVariant[];
  modifier_groups: ModifierGroup[];
}

export interface DeliveryZone {
  id?: number;
  name: string;
  cost: number;
  min_order_amount?: number | null;
  free_shipping_threshold?: number | null;
  estimated_minutes?: number | null;
  is_active: boolean;
  position: number;
  aliases: string[];
}

export interface CatalogSheetLink {
  entity: "products" | "categories" | "zones";
  sheet_url: string;
  last_synced_at?: string | null;
  last_row_count?: number | null;
  last_error?: string | null;
}

export type CouponDiscountType = "percentage" | "fixed" | "free_delivery";

export interface Coupon {
  id?: number;
  code: string;
  description?: string;
  discount_type: CouponDiscountType;
  discount_value: number;
  max_discount_amount?: number | null;
  min_order_amount?: number | null;
  starts_at?: string | null;
  ends_at?: string | null;
  usage_limit?: number | null;
  used_count?: number;
  per_customer_limit?: number | null;
  is_active: boolean;
  created_at?: string;
}

export interface AppliedCoupon {
  code: string;
  label: string;
  amount: number;
}

export type OrderStatus =
  | "pending"
  | "confirmed"
  | "preparing"
  | "ready"
  | "out_for_delivery"
  | "completed"
  | "cancelled";

export type PaymentStatus =
  | "unpaid"
  | "pending_verification"
  | "paid"
  | "rejected"
  | "refunded";

export interface OrderItem {
  id: number;
  product_name: string;
  variant_label: string;
  unit_price: number;
  quantity: number;
  subtotal: number;
  notes?: string | null;
}

export interface Order {
  id: number;
  public_code: string;
  source: string;
  customer_name: string;
  customer_phone: string;
  customer_email?: string | null;
  fulfillment_type: "delivery" | "pickup" | "digital";
  delivery_zone_name?: string | null;
  delivery_address?: string | null;
  delivery_details?: string | null;
  scheduled_for?: string | null;
  subtotal: number;
  delivery_cost: number;
  payment_fee: number;
  discount: number;
  coupon_code?: string | null;
  total: number;
  status: OrderStatus;
  payment_method: "transfer" | "cash" | "wompi";
  payment_status: PaymentStatus;
  payment_proof_key?: string | null;
  payment_proof_url?: string | null;
  notes?: string | null;
  items: OrderItem[];
  created_at: string;
}
