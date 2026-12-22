package port

import (
	"context"

	"zerebro/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

type CouponRepository interface {
	Create(ctx context.Context, c *domain.Coupon) (*domain.Coupon, error)
	Update(ctx context.Context, c *domain.Coupon) (*domain.Coupon, error)
	Delete(ctx context.Context, orgID, couponID int64) error
	ListByOrgID(ctx context.Context, orgID int64) (domain.Coupons, error)
	GetByCode(ctx context.Context, orgID int64, code string) (*domain.Coupon, error)
	// CountCustomerRedemptions returns how many times this phone number has already
	// redeemed this coupon within this org, for PerCustomerLimit enforcement.
	CountCustomerRedemptions(ctx context.Context, orgID, couponID int64, customerPhone string) (int, error)
	// IncrementUsageTrx atomically increments used_count only if usage_limit hasn't
	// been reached (or has none), returning false if the increment was refused —
	// the caller must then abort the whole order transaction, since the customer
	// agreed to a total that assumed this coupon would apply.
	IncrementUsageTrx(ctx context.Context, tx pgx.Tx, couponID int64) (bool, error)
	InsertRedemptionTrx(ctx context.Context, tx pgx.Tx, r *domain.CouponRedemption) error
}

type CouponService interface {
	Create(ctx context.Context, orgID int64, c domain.Coupon) (*domain.Coupon, error)
	Update(ctx context.Context, orgID, couponID int64, c domain.Coupon) (*domain.Coupon, error)
	Delete(ctx context.Context, orgID, couponID int64) error
	ListByOrgID(ctx context.Context, orgID int64) (domain.Coupons, error)
}
