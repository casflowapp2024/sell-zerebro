package httphandler

import (
	"net/http"
	"strconv"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/gin-gonic/gin"
)

type CouponHandler struct {
	svc port.CouponService
}

func NewCouponHandler(svc port.CouponService) *CouponHandler {
	return &CouponHandler{svc: svc}
}

type couponDTO struct {
	ID                int64      `json:"id,omitempty"`
	Code              string     `json:"code" binding:"required,max=40"`
	Description       string     `json:"description,omitempty"`
	DiscountType      string     `json:"discount_type" binding:"required"`
	DiscountValue     float64    `json:"discount_value"`
	MaxDiscountAmount *float64   `json:"max_discount_amount,omitempty"`
	MinOrderAmount    *float64   `json:"min_order_amount,omitempty"`
	StartsAt          *time.Time `json:"starts_at,omitempty"`
	EndsAt            *time.Time `json:"ends_at,omitempty"`
	UsageLimit        *int       `json:"usage_limit,omitempty"`
	UsedCount         int        `json:"used_count,omitempty"`
	PerCustomerLimit  *int       `json:"per_customer_limit,omitempty"`
	IsActive          bool       `json:"is_active"`
	CreatedAt         *time.Time `json:"created_at,omitempty"`
}

func toCouponDTO(c *domain.Coupon) couponDTO {
	created := c.CreatedAt
	return couponDTO{
		ID:                c.ID,
		Code:              c.Code,
		Description:       c.Description,
		DiscountType:      c.DiscountType,
		DiscountValue:     c.DiscountValue,
		MaxDiscountAmount: c.MaxDiscountAmount,
		MinOrderAmount:    c.MinOrderAmount,
		StartsAt:          c.StartsAt,
		EndsAt:            c.EndsAt,
		UsageLimit:        c.UsageLimit,
		UsedCount:         c.UsedCount,
		PerCustomerLimit:  c.PerCustomerLimit,
		IsActive:          c.IsActive,
		CreatedAt:         &created,
	}
}

func fromCouponDTO(req couponDTO) domain.Coupon {
	return domain.Coupon{
		Code:              req.Code,
		Description:       req.Description,
		DiscountType:      req.DiscountType,
		DiscountValue:     req.DiscountValue,
		MaxDiscountAmount: req.MaxDiscountAmount,
		MinOrderAmount:    req.MinOrderAmount,
		StartsAt:          req.StartsAt,
		EndsAt:            req.EndsAt,
		UsageLimit:        req.UsageLimit,
		PerCustomerLimit:  req.PerCustomerLimit,
		IsActive:          req.IsActive,
	}
}

func (h *CouponHandler) Create(c *gin.Context) {
	var req couponDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	coupon, err := h.svc.Create(c.Request.Context(), orgID, fromCouponDTO(req))
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, toCouponDTO(coupon))
}

func (h *CouponHandler) List(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	coupons, err := h.svc.ListByOrgID(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]couponDTO, len(coupons))
	for i := range coupons {
		out[i] = toCouponDTO(&coupons[i])
	}
	handleSuccess(c, http.StatusOK, out)
}

func (h *CouponHandler) Update(c *gin.Context) {
	couponID, err := strconv.ParseInt(c.Param("coupon_id"), 10, 64)
	if err != nil || couponID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	var req couponDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	coupon, err := h.svc.Update(c.Request.Context(), orgID, couponID, fromCouponDTO(req))
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toCouponDTO(coupon))
}

func (h *CouponHandler) Delete(c *gin.Context) {
	couponID, err := strconv.ParseInt(c.Param("coupon_id"), 10, 64)
	if err != nil || couponID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	if err := h.svc.Delete(c.Request.Context(), orgID, couponID); err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, gin.H{"deleted": true})
}
