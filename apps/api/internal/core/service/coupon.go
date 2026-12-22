package service

import (
	"context"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
)

type CouponService struct {
	couponRepo port.CouponRepository
}

func NewCouponService(couponRepo port.CouponRepository) *CouponService {
	return &CouponService{couponRepo: couponRepo}
}

func (s *CouponService) Create(ctx context.Context, orgID int64, c domain.Coupon) (*domain.Coupon, error) {
	c.OrgID = orgID
	c.Normalize()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return s.couponRepo.Create(ctx, &c)
}

func (s *CouponService) Update(ctx context.Context, orgID, couponID int64, c domain.Coupon) (*domain.Coupon, error) {
	c.ID = couponID
	c.OrgID = orgID
	c.Normalize()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return s.couponRepo.Update(ctx, &c)
}

func (s *CouponService) Delete(ctx context.Context, orgID, couponID int64) error {
	return s.couponRepo.Delete(ctx, orgID, couponID)
}

func (s *CouponService) ListByOrgID(ctx context.Context, orgID int64) (domain.Coupons, error) {
	return s.couponRepo.ListByOrgID(ctx, orgID)
}
