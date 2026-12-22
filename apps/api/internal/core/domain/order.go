package domain

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"strings"
	"time"

	"zerebro/internal/enums"
)

type Customer struct {
	ID        int64
	OrgID     int64
	FullName  string
	Phone     string
	Email     *string
	Notes     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type SelectedModifier struct {
	ModifierID int64   `json:"modifier_id,omitempty"`
	GroupName  string  `json:"group_name,omitempty"`
	Name       string  `json:"name"`
	PriceDelta float64 `json:"price_delta"`
}

type OrderItemInput struct {
	ProductID         int64              `json:"product_id" binding:"required,min=1"`
	VariantID         int64              `json:"variant_id" binding:"required,min=1"`
	Quantity          int                `json:"quantity" binding:"required,min=1"`
	SelectedModifiers []SelectedModifier `json:"selected_modifiers,omitempty"`
	Notes             *string            `json:"notes,omitempty"`
}

type OrderItem struct {
	ID                int64              `json:"id,omitempty"`
	OrderID           int64              `json:"order_id,omitempty"`
	OrgID             int64              `json:"org_id,omitempty"`
	ProductID         *int64             `json:"product_id,omitempty"`
	VariantID         *int64             `json:"variant_id,omitempty"`
	ProductName       string             `json:"product_name"`
	VariantLabel      string             `json:"variant_label"`
	UnitPrice         float64            `json:"unit_price"`
	Quantity          int                `json:"quantity"`
	Subtotal          float64            `json:"subtotal"`
	SelectedModifiers []SelectedModifier `json:"selected_modifiers"`
	Notes             *string            `json:"notes,omitempty"`
}

type Order struct {
	ID               int64
	OrgID            int64
	CustomerID       int64
	PublicCode       string
	Source           string
	FulfillmentType  string
	DeliveryZoneID   *int64
	DeliveryZoneName *string
	DeliveryAddress  *string
	DeliveryDetails  *string
	ScheduledFor     *time.Time
	Subtotal         float64
	DeliveryCost     float64
	PaymentFee       float64
	Discount         float64
	CouponCode       *string
	Total            float64
	Status           string
	PaymentMethod    string
	PaymentStatus    string
	PaymentProofKey  *string
	GatewayReference *string
	Notes            *string
	CreatedAt        time.Time
	UpdatedAt        time.Time

	// Hydrated fields
	ResolvedPaymentProofURL *string
	CustomerName            string
	CustomerPhone           string
	CustomerEmail *string
	Items         []OrderItem
}

type Orders []Order

type CreateOrderInput struct {
	Source          string
	CustomerName    string
	CustomerPhone   string
	CustomerEmail   *string
	FulfillmentType string
	DeliveryZoneID  *int64
	DeliveryAddress *string
	DeliveryDetails *string
	ScheduledFor    *time.Time
	PaymentMethod   string
	PaymentProofKey *string
	CouponCode      *string
	Notes           *string
	Items           []OrderItemInput
}

type OrderQuote struct {
	Items            []OrderItem    `json:"items"`
	Subtotal         float64        `json:"subtotal"`
	DeliveryCost     float64        `json:"delivery_cost"`
	PaymentFee       float64        `json:"payment_fee"`
	SurchargePercent float64        `json:"surcharge_percent"`
	Discount         float64        `json:"discount"`
	AppliedCoupon    *AppliedCoupon `json:"applied_coupon,omitempty"`
	Total            float64        `json:"total"`
	MeetsZoneMinimum bool           `json:"meets_zone_minimum"`
	MissingForMin    float64        `json:"missing_for_min"`
	// Free shipping, surfaced so the storefront can show "you're $X away from free
	// delivery" instead of the threshold existing only in the zone's own config.
	// FreeShippingThreshold is nil when the zone has none configured.
	FreeShippingThreshold  *float64 `json:"free_shipping_threshold,omitempty"`
	MissingForFreeShipping float64  `json:"missing_for_free_shipping"`
}

// ======================== Pricing & Building ========================

func GenerateOrderCode() string {
	buf := make([]byte, enums.OrderCodeBytes)
	_, _ = rand.Read(buf)
	return enums.OrderCodePrefix + strings.ToUpper(hex.EncodeToString(buf))
}

func (in *CreateOrderInput) Normalize() {
	in.CustomerName = strings.TrimSpace(in.CustomerName)
	in.CustomerPhone = strings.TrimSpace(in.CustomerPhone)
	in.FulfillmentType = strings.ToLower(strings.TrimSpace(in.FulfillmentType))
	in.PaymentMethod = strings.ToLower(strings.TrimSpace(in.PaymentMethod))
	if in.Source == "" {
		in.Source = enums.OrderSourceStorefront
	}
	if in.DeliveryAddress != nil {
		t := strings.TrimSpace(*in.DeliveryAddress)
		if t == "" {
			in.DeliveryAddress = nil
		} else {
			in.DeliveryAddress = &t
		}
	}
	if in.CouponCode != nil {
		c := strings.ToUpper(StripAccents(strings.TrimSpace(*in.CouponCode)))
		if c == "" {
			in.CouponCode = nil
		} else {
			in.CouponCode = &c
		}
	}
}

// BuildOrderQuote prices every item against authoritative catalog data, applies active
// promotions, delivery zone rules, an optional coupon, and optional Wompi surcharge.
//
// coupon may be nil (no coupon applied). When non-nil, couponCustomerUses must be the
// number of times this same customer has already redeemed it — the caller looks this
// up via the repository, since BuildOrderQuote itself does no I/O; the domain only
// decides whether that count, combined with the coupon's own rules, still allows this
// redemption.
func BuildOrderQuote(
	input CreateOrderInput,
	catalog Products,
	zone *DeliveryZone,
	sf StorefrontConfig,
	timezone string,
	now time.Time,
	coupon *Coupon,
	couponCustomerUses int,
) (*OrderQuote, error) {
	if len(input.Items) == 0 {
		return nil, ErrOrderItemsEmpty
	}
	if _, ok := enums.ValidFulfillmentTypes[input.FulfillmentType]; !ok {
		return nil, ErrInvalidFulfillmentType
	}
	if _, ok := enums.ValidPaymentMethods[input.PaymentMethod]; !ok {
		return nil, ErrInvalidPaymentMethod
	}

	prodByID := make(map[int64]Product, len(catalog))
	for _, p := range catalog {
		prodByID[p.ID] = p
	}

	items := make([]OrderItem, 0, len(input.Items))
	subtotal := 0.0

	for _, line := range input.Items {
		prod, ok := prodByID[line.ProductID]
		if !ok {
			return nil, ErrVariantNotFound
		}
		// A merchant can turn a whole product off (sold out everywhere) independently
		// of turning off one of its variants (sold out in that size/presentation only).
		// Both must be enforced here, in the domain, so no caller of BuildOrderQuote can
		// accidentally sell something the merchant marked unavailable.
		if !prod.IsActive {
			return nil, ErrProductUnavailable
		}

		var matchedVariant *ProductVariant
		for i := range prod.Variants {
			if prod.Variants[i].ID == line.VariantID {
				matchedVariant = &prod.Variants[i]
				break
			}
		}
		if matchedVariant == nil {
			return nil, ErrVariantNotFound
		}
		if !matchedVariant.IsActive {
			return nil, ErrVariantUnavailable
		}
		if matchedVariant.Stock.TrackInventory && matchedVariant.Stock.Available() < line.Quantity {
			return nil, ErrInsufficientStock
		}

		baseUnit := prod.Promotion.ApplyTo(matchedVariant.Price, now, timezone)

		// Never trust price_delta, name, or group_name from the client: resolve every
		// selected modifier against this product's real modifier groups so the price
		// charged always matches the catalog, then enforce each group's min/max/required
		// constraints against that resolved selection.
		mods, err := prod.ModifierGroups.ResolveSelection(line.SelectedModifiers)
		if err != nil {
			return nil, err
		}
		if err := prod.ModifierGroups.ValidateSelection(mods); err != nil {
			return nil, err
		}

		modDelta := 0.0
		for _, m := range mods {
			modDelta += m.PriceDelta
		}

		unitPrice := roundMoney(baseUnit + modDelta)
		lineSub := roundMoney(unitPrice * float64(line.Quantity))
		subtotal = roundMoney(subtotal + lineSub)

		pid := prod.ID
		vid := matchedVariant.ID
		items = append(items, OrderItem{
			ProductID:         &pid,
			VariantID:         &vid,
			ProductName:       prod.Name,
			VariantLabel:      matchedVariant.Label,
			UnitPrice:         unitPrice,
			Quantity:          line.Quantity,
			Subtotal:          lineSub,
			SelectedModifiers: mods,
			Notes:             line.Notes,
		})
	}

	// Validated against the subtotal computed above, but not yet priced against
	// delivery cost (free_delivery needs it, and delivery cost is computed next).
	if coupon != nil {
		if err := coupon.IsRedeemableAt(now, subtotal, couponCustomerUses); err != nil {
			return nil, err
		}
	}

	deliveryCost := 0.0
	meetsMin := true
	missingMin := 0.0
	var freeShippingThreshold *float64
	missingForFreeShipping := 0.0
	if input.FulfillmentType == enums.FulfillmentDelivery && zone != nil {
		// Delivery cost and the zone's own minimum/free-shipping thresholds are
		// always evaluated against the ORIGINAL subtotal, never one already reduced
		// by a coupon — otherwise a coupon could knock an order below the zone's
		// minimum or accidentally unlock free shipping it hadn't earned.
		deliveryCost = zone.ShippingCostFor(subtotal)
		if zone.MinOrderAmount != nil && subtotal < *zone.MinOrderAmount {
			meetsMin = false
			missingMin = roundMoney(*zone.MinOrderAmount - subtotal)
		}
		if zone.FreeShippingThreshold != nil {
			t := *zone.FreeShippingThreshold
			freeShippingThreshold = &t
			if subtotal < t {
				missingForFreeShipping = roundMoney(t - subtotal)
			}
		}
	}

	// The coupon discount is computed last, against the already-final subtotal and
	// delivery cost, and is capped (see Coupon.DiscountFor) so it can never exceed
	// subtotal (protecting the delivery cost from being discounted away by a
	// percentage/fixed coupon) or exceed the delivery cost itself (for free_delivery).
	discount := 0.0
	var appliedCoupon *AppliedCoupon
	if coupon != nil {
		discount = coupon.DiscountFor(subtotal, deliveryCost)
		if discount > 0 {
			appliedCoupon = &AppliedCoupon{Code: coupon.Code, Label: coupon.Label(), Amount: discount}
		}
	}

	preFeeTotal := roundMoney(subtotal + deliveryCost - discount)
	surchargePct := 0.0
	paymentFee := 0.0
	if input.PaymentMethod == enums.PaymentMethodWompi && sf.PaymentMethods.WompiSurchargePercent > 0 {
		surchargePct = sf.PaymentMethods.WompiSurchargePercent
		paymentFee = roundMoney(preFeeTotal * (surchargePct / 100.0))
	}

	total := roundMoney(preFeeTotal + paymentFee)
	return &OrderQuote{
		Items:                  items,
		Subtotal:               subtotal,
		DeliveryCost:           deliveryCost,
		PaymentFee:             paymentFee,
		SurchargePercent:       surchargePct,
		Discount:               discount,
		AppliedCoupon:          appliedCoupon,
		Total:                  total,
		MeetsZoneMinimum:       meetsMin,
		MissingForMin:          missingMin,
		FreeShippingThreshold:  freeShippingThreshold,
		MissingForFreeShipping: missingForFreeShipping,
	}, nil
}

// ValidateOrderForCreation enforces checkout invariants before persisting an order.
// A store that is closed right now can still take the order, but only as a scheduled
// order for a future moment inside its business hours; an unscheduled order while
// closed is rejected outright rather than silently queued for "whenever".
func ValidateOrderForCreation(
	input CreateOrderInput,
	quote *OrderQuote,
	zone *DeliveryZone,
	sf StorefrontConfig,
	now time.Time,
	timezone string,
) error {
	if input.CustomerName == "" || input.CustomerPhone == "" {
		return ErrCustomerInfoRequired
	}
	if input.FulfillmentType == enums.FulfillmentDelivery {
		if zone == nil || input.DeliveryAddress == nil || *input.DeliveryAddress == "" {
			return ErrDeliveryAddressRequired
		}
		if !quote.MeetsZoneMinimum {
			return ErrDeliveryZoneMinOrder
		}
	}
	if input.PaymentMethod == enums.PaymentMethodTransfer && sf.PaymentMethods.TransferRequireProof {
		if input.PaymentProofKey == nil || strings.TrimSpace(*input.PaymentProofKey) == "" {
			return ErrTransferProofRequired
		}
	}

	if input.ScheduledFor != nil {
		if !sf.FulfillmentModes.ScheduledEnabled {
			return ErrSchedulingDisabled
		}
		return sf.ValidateScheduledFor(*input.ScheduledFor, now, timezone)
	}
	if !sf.IsOpenAt(now, timezone) {
		return ErrStoreClosed
	}
	return nil
}

func InitialPaymentStatus(method string, proofKey *string) string {
	if method == enums.PaymentMethodTransfer && proofKey != nil && strings.TrimSpace(*proofKey) != "" {
		return enums.PaymentStatusPendingVerification
	}
	return enums.PaymentStatusUnpaid
}

func ValidateOrderStatus(status string) error {
	if _, ok := enums.ValidOrderStatuses[status]; !ok {
		return ErrInvalidOrderStatus
	}
	return nil
}

func ValidatePaymentStatus(status string) error {
	if _, ok := enums.ValidPaymentStatuses[status]; !ok {
		return ErrInvalidPaymentStatus
	}
	return nil
}

func roundMoney(v float64) float64 {
	return math.Round(v*100) / 100
}
