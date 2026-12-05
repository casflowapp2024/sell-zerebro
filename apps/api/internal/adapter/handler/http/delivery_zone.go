package httphandler

import (
	"net/http"
	"strconv"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/gin-gonic/gin"
)

type DeliveryZoneHandler struct {
	svc port.DeliveryZoneService
}

func NewDeliveryZoneHandler(svc port.DeliveryZoneService) *DeliveryZoneHandler {
	return &DeliveryZoneHandler{svc: svc}
}

type deliveryZoneDTO struct {
	ID                    int64    `json:"id,omitempty"`
	Name                  string   `json:"name" binding:"required,min=1,max=120"`
	Cost                  float64  `json:"cost" binding:"gte=0"`
	MinOrderAmount        *float64 `json:"min_order_amount,omitempty"`
	FreeShippingThreshold *float64 `json:"free_shipping_threshold,omitempty"`
	EstimatedMinutes      *int     `json:"estimated_minutes,omitempty"`
	IsActive              bool     `json:"is_active"`
	Position              int      `json:"position"`
	Aliases               []string `json:"aliases"`
}

func toDeliveryZoneDTO(z *domain.DeliveryZone) deliveryZoneDTO {
	aliases := z.Aliases
	if aliases == nil {
		aliases = []string{}
	}
	return deliveryZoneDTO{
		ID:                    z.ID,
		Name:                  z.Name,
		Cost:                  z.Cost,
		MinOrderAmount:        z.MinOrderAmount,
		FreeShippingThreshold: z.FreeShippingThreshold,
		EstimatedMinutes:      z.EstimatedMinutes,
		IsActive:              z.IsActive,
		Position:              z.Position,
		Aliases:               aliases,
	}
}

func (h *DeliveryZoneHandler) Create(c *gin.Context) {
	var req deliveryZoneDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	z, err := h.svc.Create(c.Request.Context(), orgID, domain.DeliveryZone{
		Name:                  req.Name,
		Cost:                  req.Cost,
		MinOrderAmount:        req.MinOrderAmount,
		FreeShippingThreshold: req.FreeShippingThreshold,
		EstimatedMinutes:      req.EstimatedMinutes,
		IsActive:              req.IsActive,
		Position:              req.Position,
		Aliases:               req.Aliases,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, toDeliveryZoneDTO(z))
}

func (h *DeliveryZoneHandler) List(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	zones, err := h.svc.List(c.Request.Context(), orgID, false)
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]deliveryZoneDTO, len(zones))
	for i := range zones {
		out[i] = toDeliveryZoneDTO(&zones[i])
	}
	handleSuccess(c, http.StatusOK, out)
}

func (h *DeliveryZoneHandler) Update(c *gin.Context) {
	zoneID, err := strconv.ParseInt(c.Param("zone_id"), 10, 64)
	if err != nil || zoneID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	var req deliveryZoneDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	z, err := h.svc.Update(c.Request.Context(), orgID, zoneID, domain.DeliveryZone{
		Name:                  req.Name,
		Cost:                  req.Cost,
		MinOrderAmount:        req.MinOrderAmount,
		FreeShippingThreshold: req.FreeShippingThreshold,
		EstimatedMinutes:      req.EstimatedMinutes,
		IsActive:              req.IsActive,
		Position:              req.Position,
		Aliases:               req.Aliases,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toDeliveryZoneDTO(z))
}

func (h *DeliveryZoneHandler) Delete(c *gin.Context) {
	zoneID, err := strconv.ParseInt(c.Param("zone_id"), 10, 64)
	if err != nil || zoneID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	if err := h.svc.Delete(c.Request.Context(), orgID, zoneID); err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, gin.H{"deleted": true})
}

func (h *DeliveryZoneHandler) ListPublic(c *gin.Context) {
	slug := c.Param("slug")
	zones, err := h.svc.ListPublicByStoreSlug(c.Request.Context(), slug)
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]deliveryZoneDTO, len(zones))
	for i := range zones {
		out[i] = toDeliveryZoneDTO(&zones[i])
	}
	handleSuccess(c, http.StatusOK, out)
}
