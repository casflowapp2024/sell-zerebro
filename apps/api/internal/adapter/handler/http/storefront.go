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

type StorefrontHandler struct {
	svc port.StorefrontService
}

func NewStorefrontHandler(svc port.StorefrontService) *StorefrontHandler {
	return &StorefrontHandler{svc: svc}
}

type storefrontConfigDTO struct {
	OrgID            int64                       `json:"org_id,omitempty"`
	ThemePreset      string                      `json:"theme_preset" binding:"required"`
	Colors           domain.StorefrontColors     `json:"colors" binding:"required"`
	Typography       domain.StorefrontTypography `json:"typography"`
	Hero             domain.StorefrontHero       `json:"hero"`
	BusinessHours    []domain.BusinessHour       `json:"business_hours"`
	FulfillmentModes domain.FulfillmentModes     `json:"fulfillment_modes"`
	PaymentMethods   domain.PaymentMethods       `json:"payment_methods"`
	SocialLinks      domain.SocialLinks          `json:"social_links"`
	IsPublished      bool                        `json:"is_published"`
	UpdatedAt        *time.Time                  `json:"updated_at,omitempty"`
}

func toStorefrontDTO(cfg *domain.StorefrontConfig) storefrontConfigDTO {
	updated := cfg.UpdatedAt
	return storefrontConfigDTO{
		OrgID:            cfg.OrgID,
		ThemePreset:      cfg.ThemePreset,
		Colors:           cfg.Colors,
		Typography:       cfg.Typography,
		Hero:             cfg.Hero,
		BusinessHours:    cfg.BusinessHours,
		FulfillmentModes: cfg.FulfillmentModes,
		PaymentMethods:   cfg.PaymentMethods,
		SocialLinks:      cfg.SocialLinks,
		IsPublished:      cfg.IsPublished,
		UpdatedAt:        &updated,
	}
}

func (h *StorefrontHandler) Get(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	cfg, err := h.svc.GetByOrgID(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toStorefrontDTO(cfg))
}

func (h *StorefrontHandler) Update(c *gin.Context) {
	var req storefrontConfigDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}

	orgID := c.GetInt64(enums.ContextKeyOrgID)
	updated, err := h.svc.Update(c.Request.Context(), orgID, domain.StorefrontConfig{
		ThemePreset:      req.ThemePreset,
		Colors:           req.Colors,
		Typography:       req.Typography,
		Hero:             req.Hero,
		BusinessHours:    req.BusinessHours,
		FulfillmentModes: req.FulfillmentModes,
		PaymentMethods:   req.PaymentMethods,
		SocialLinks:      req.SocialLinks,
		IsPublished:      req.IsPublished,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toStorefrontDTO(updated))
}

func (h *StorefrontHandler) GetPublicBySlug(c *gin.Context) {
	slug := c.Param("slug")
	pub, err := h.svc.GetPublicBySlug(c.Request.Context(), slug)
	if err != nil {
		handleError(c, err)
		return
	}

	handleSuccess(c, http.StatusOK, gin.H{
		"organization": toOrgResponse(&pub.Organization),
		"config":       toStorefrontDTO(&pub.Config),
		"is_open_now":  pub.IsOpenNow,
	})
}

func (h *StorefrontHandler) ResolveCustomDomain(c *gin.Context) {
	host := c.Query("host")
	if host == "" {
		handleError(c, domain.ErrBadInput)
		return
	}

	slug, err := h.svc.ResolveCustomDomain(c.Request.Context(), host)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, gin.H{"slug": slug})
}

// AllowTLS is queried by Caddy's on_demand_tls.ask endpoint before issuing SSL.
func (h *StorefrontHandler) AllowTLS(c *gin.Context) {
	host := c.Query("domain")
	if host == "" {
		c.Status(http.StatusBadRequest)
		return
	}
	if _, err := h.svc.ResolveCustomDomain(c.Request.Context(), host); err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Status(http.StatusOK)
}

type addDomainRequest struct {
	Domain string `json:"domain" binding:"required"`
}

func (h *StorefrontHandler) ListDomains(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	list, err := h.svc.ListCustomDomains(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, list)
}

func (h *StorefrontHandler) AddDomain(c *gin.Context) {
	var req addDomainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	cd, err := h.svc.AddCustomDomain(c.Request.Context(), orgID, req.Domain)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, cd)
}

func (h *StorefrontHandler) VerifyDomain(c *gin.Context) {
	domainID, err := strconv.ParseInt(c.Param("domain_id"), 10, 64)
	if err != nil || domainID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	cd, err := h.svc.VerifyCustomDomain(c.Request.Context(), orgID, domainID)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, cd)
}

func (h *StorefrontHandler) DeleteDomain(c *gin.Context) {
	domainID, err := strconv.ParseInt(c.Param("domain_id"), 10, 64)
	if err != nil || domainID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	if err := h.svc.DeleteCustomDomain(c.Request.Context(), orgID, domainID); err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, gin.H{"deleted": true})
}
