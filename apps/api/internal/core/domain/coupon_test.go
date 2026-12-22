package domain

import (
	"errors"
	"testing"
	"time"

	"zerebro/internal/enums"
)

func TestCouponNormalizeUppercasesAndStripsAccents(t *testing.T) {
	c := Coupon{Code: "  bienvenída  "}
	c.Normalize()
	if c.Code != "BIENVENIDA" {
		t.Fatalf("expected normalized code BIENVENIDA, got %q", c.Code)
	}
}

func TestCouponValidate(t *testing.T) {
	cases := []struct {
		name    string
		coupon  Coupon
		wantErr error
	}{
		{"empty code", Coupon{Code: "", DiscountType: enums.CouponDiscountFixed, DiscountValue: 1000}, ErrCouponCodeRequired},
		{"unknown type", Coupon{Code: "X", DiscountType: "bogus", DiscountValue: 1000}, ErrInvalidCoupon},
		{"zero value for fixed", Coupon{Code: "X", DiscountType: enums.CouponDiscountFixed, DiscountValue: 0}, ErrInvalidCoupon},
		{"percentage over 100", Coupon{Code: "X", DiscountType: enums.CouponDiscountPercentage, DiscountValue: 150}, ErrInvalidCoupon},
		{"valid percentage", Coupon{Code: "X", DiscountType: enums.CouponDiscountPercentage, DiscountValue: 20}, nil},
		{"valid fixed", Coupon{Code: "X", DiscountType: enums.CouponDiscountFixed, DiscountValue: 5000}, nil},
		{"free delivery needs no value", Coupon{Code: "X", DiscountType: enums.CouponDiscountFreeDelivery, DiscountValue: 0}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.coupon.Validate()
			if tc.wantErr == nil && err != nil {
				t.Fatalf("expected valid, got %v", err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestCouponValidateRejectsEndBeforeStart(t *testing.T) {
	start := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	c := Coupon{
		Code: "X", DiscountType: enums.CouponDiscountFixed, DiscountValue: 1000,
		StartsAt: &start, EndsAt: &end,
	}
	if err := c.Validate(); !errors.Is(err, ErrInvalidCoupon) {
		t.Fatalf("expected ErrInvalidCoupon, got %v", err)
	}
}

func TestCouponIsRedeemableAt(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	starts := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	ends := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	limit := 5
	perCustomer := 1
	minOrder := 50000.0

	cases := []struct {
		name         string
		coupon       Coupon
		subtotal     float64
		customerUses int
		wantErr      error
	}{
		{"inactive", Coupon{IsActive: false}, 100000, 0, ErrCouponInactive},
		{"not started yet", Coupon{IsActive: true, StartsAt: &starts}, 100000, 0, ErrCouponNotStarted},
		{"expired", Coupon{IsActive: true, EndsAt: &ends}, 100000, 0, ErrCouponExpired},
		{"usage limit reached", Coupon{IsActive: true, UsageLimit: &limit, UsedCount: 5}, 100000, 0, ErrCouponExhausted},
		{"customer already used it", Coupon{IsActive: true, PerCustomerLimit: &perCustomer}, 100000, 1, ErrCouponCustomerLimit},
		{"below minimum order", Coupon{IsActive: true, MinOrderAmount: &minOrder}, 10000, 0, ErrCouponMinOrder},
		{"all good", Coupon{IsActive: true, UsageLimit: &limit, UsedCount: 1, PerCustomerLimit: &perCustomer, MinOrderAmount: &minOrder}, 100000, 0, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.coupon.IsRedeemableAt(now, tc.subtotal, tc.customerUses)
			if tc.wantErr == nil && err != nil {
				t.Fatalf("expected redeemable, got %v", err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestCouponDiscountForPercentage(t *testing.T) {
	c := Coupon{DiscountType: enums.CouponDiscountPercentage, DiscountValue: 20}
	if got := c.DiscountFor(100000, 12000); got != 20000 {
		t.Fatalf("expected 20000, got %v", got)
	}
}

func TestCouponDiscountForPercentageRespectsMaxCap(t *testing.T) {
	maxDiscount := 5000.0
	c := Coupon{DiscountType: enums.CouponDiscountPercentage, DiscountValue: 50, MaxDiscountAmount: &maxDiscount}
	// 50% of 100000 would be 50000, but the cap limits it to 5000.
	if got := c.DiscountFor(100000, 12000); got != 5000 {
		t.Fatalf("expected discount capped at 5000, got %v", got)
	}
}

func TestCouponDiscountForFixedNeverExceedsSubtotal(t *testing.T) {
	// A $50.000 fixed coupon against a $20.000 subtotal must not eat into the
	// delivery cost — it caps at the subtotal itself.
	c := Coupon{DiscountType: enums.CouponDiscountFixed, DiscountValue: 50000}
	if got := c.DiscountFor(20000, 12000); got != 20000 {
		t.Fatalf("expected discount capped at subtotal (20000), got %v", got)
	}
}

func TestCouponDiscountForFreeDeliveryEqualsDeliveryCost(t *testing.T) {
	c := Coupon{DiscountType: enums.CouponDiscountFreeDelivery}
	if got := c.DiscountFor(100000, 15000); got != 15000 {
		t.Fatalf("expected discount equal to delivery cost (15000), got %v", got)
	}
}

func TestCouponDiscountForFreeDeliveryWithNoDeliveryCostIsZero(t *testing.T) {
	// Pickup orders have no delivery cost; a free_delivery coupon shouldn't manufacture
	// a discount out of nowhere.
	c := Coupon{DiscountType: enums.CouponDiscountFreeDelivery}
	if got := c.DiscountFor(100000, 0); got != 0 {
		t.Fatalf("expected 0 discount with no delivery cost, got %v", got)
	}
}

func TestCouponLabel(t *testing.T) {
	cases := []struct {
		name   string
		coupon Coupon
		want   string
	}{
		{"percentage", Coupon{DiscountType: enums.CouponDiscountPercentage, DiscountValue: 20}, "-20%"},
		{"fixed", Coupon{DiscountType: enums.CouponDiscountFixed, DiscountValue: 5000}, "-$5.000"},
		{"free delivery", Coupon{DiscountType: enums.CouponDiscountFreeDelivery}, "Domicilio gratis"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.coupon.Label(); got != tc.want {
				t.Fatalf("Label() = %q, want %q", got, tc.want)
			}
		})
	}
}
