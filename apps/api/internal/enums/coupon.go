package enums

const (
	CouponDiscountPercentage   = "percentage"
	CouponDiscountFixed        = "fixed"
	CouponDiscountFreeDelivery = "free_delivery"

	// CouponCodeMaxLength mirrors the `code VARCHAR(40)` column in migration
	// 000009_coupons.
	CouponCodeMaxLength = 40
)

var ValidCouponDiscountTypes = map[string]struct{}{
	CouponDiscountPercentage:   {},
	CouponDiscountFixed:        {},
	CouponDiscountFreeDelivery: {},
}
