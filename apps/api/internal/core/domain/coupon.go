package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"zerebro/internal/enums"
)

// Coupon is a merchant-defined discount code. DiscountValue is unused for
// CouponDiscountFreeDelivery, where the discount is exactly the order's delivery
// cost rather than a configured amount.
type Coupon struct {
	ID                int64
	OrgID             int64
	Code              string
	Description       string
	DiscountType      string
	DiscountValue     float64
	MaxDiscountAmount *float64
	MinOrderAmount    *float64
	StartsAt          *time.Time
	EndsAt            *time.Time
	UsageLimit        *int
	UsedCount         int
	PerCustomerLimit  *int
	IsActive          bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type Coupons []Coupon

// CouponRedemption records one order's use of a coupon, for reporting and for
// enforcing PerCustomerLimit on future orders.
type CouponRedemption struct {
	ID         int64
	OrgID      int64
	CouponID   int64
	OrderID    int64
	CustomerID *int64
	Amount     float64
	CreatedAt  time.Time
}

// AppliedCoupon describes a coupon as it affected one specific quote, for display
// in the checkout summary and for persisting on the order.
type AppliedCoupon struct {
	Code   string  `json:"code"`
	Label  string  `json:"label"`
	Amount float64 `json:"amount"`
}

func (c *Coupon) Normalize() {
	c.Code = strings.ToUpper(StripAccents(strings.TrimSpace(c.Code)))
	c.Description = strings.TrimSpace(c.Description)
	c.DiscountType = strings.ToLower(strings.TrimSpace(c.DiscountType))
}

func (c Coupon) Validate() error {
	if c.Code == "" {
		return ErrCouponCodeRequired
	}
	if len(c.Code) > enums.CouponCodeMaxLength {
		return ErrCouponCodeRequired
	}
	if _, ok := enums.ValidCouponDiscountTypes[c.DiscountType]; !ok {
		return ErrInvalidCoupon
	}
	// free_delivery doesn't use DiscountValue — the discount is whatever the order's
	// actual delivery cost turns out to be, not a configured amount.
	if c.DiscountType != enums.CouponDiscountFreeDelivery && c.DiscountValue <= 0 {
		return ErrInvalidCoupon
	}
	if c.DiscountType == enums.CouponDiscountPercentage && c.DiscountValue > enums.MaxPromoPercentage {
		return ErrInvalidCoupon
	}
	if c.MaxDiscountAmount != nil && *c.MaxDiscountAmount < 0 {
		return ErrInvalidCoupon
	}
	if c.MinOrderAmount != nil && *c.MinOrderAmount < 0 {
		return ErrInvalidCoupon
	}
	if c.StartsAt != nil && c.EndsAt != nil && c.EndsAt.Before(*c.StartsAt) {
		return ErrInvalidCoupon
	}
	if c.UsageLimit != nil && *c.UsageLimit < 1 {
		return ErrInvalidCoupon
	}
	if c.PerCustomerLimit != nil && *c.PerCustomerLimit < 1 {
		return ErrInvalidCoupon
	}
	return nil
}

// IsRedeemableAt reports whether this coupon can be used right now, for this
// subtotal, by a customer who has already redeemed it customerUses times. It
// returns the specific reason it can't, because a customer needs to know *why*
// their coupon didn't work, not just that it didn't.
func (c Coupon) IsRedeemableAt(now time.Time, subtotal float64, customerUses int) error {
	if !c.IsActive {
		return ErrCouponInactive
	}
	if c.StartsAt != nil && now.Before(*c.StartsAt) {
		return ErrCouponNotStarted
	}
	if c.EndsAt != nil && now.After(*c.EndsAt) {
		return ErrCouponExpired
	}
	if c.UsageLimit != nil && c.UsedCount >= *c.UsageLimit {
		return ErrCouponExhausted
	}
	if c.PerCustomerLimit != nil && customerUses >= *c.PerCustomerLimit {
		return ErrCouponCustomerLimit
	}
	if c.MinOrderAmount != nil && subtotal < *c.MinOrderAmount {
		return ErrCouponMinOrder
	}
	return nil
}

// DiscountFor computes the monetary discount this coupon grants against a quote's
// subtotal and delivery cost. The result never exceeds subtotal for a
// percentage/fixed coupon (so a coupon can never discount the delivery cost itself,
// only the merchandise), and never exceeds deliveryCost for a free_delivery coupon
// (so it can't manufacture a discount larger than what delivery actually costs).
func (c Coupon) DiscountFor(subtotal, deliveryCost float64) float64 {
	switch c.DiscountType {
	case enums.CouponDiscountFreeDelivery:
		return roundMoney(clamp(deliveryCost, 0, deliveryCost))
	case enums.CouponDiscountPercentage:
		d := subtotal * (c.DiscountValue / 100.0)
		if c.MaxDiscountAmount != nil && d > *c.MaxDiscountAmount {
			d = *c.MaxDiscountAmount
		}
		return roundMoney(clamp(d, 0, subtotal))
	case enums.CouponDiscountFixed:
		d := c.DiscountValue
		if c.MaxDiscountAmount != nil && d > *c.MaxDiscountAmount {
			d = *c.MaxDiscountAmount
		}
		return roundMoney(clamp(d, 0, subtotal))
	default:
		return 0
	}
}

// Label describes this coupon's discount for the checkout summary line, e.g.
// "-20%", "-$3.000", or "Domicilio gratis".
func (c Coupon) Label() string {
	switch c.DiscountType {
	case enums.CouponDiscountFreeDelivery:
		return "Domicilio gratis"
	case enums.CouponDiscountPercentage:
		return fmt.Sprintf("-%s%%", strconv.FormatFloat(c.DiscountValue, 'f', -1, 64))
	default:
		return fmt.Sprintf("-$%s", formatColombianPesos(c.DiscountValue))
	}
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
