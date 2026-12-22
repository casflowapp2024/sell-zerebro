package httphandler

import (
	"io"
	"net/http"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/gin-gonic/gin"
)

type OrganizationHandler struct {
	svc port.OrganizationService
}

func NewOrganizationHandler(svc port.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{svc: svc}
}

type createOrgRequest struct {
	Name             string  `json:"name" binding:"required,min=2,max=160"`
	Slug             string  `json:"slug" binding:"required,min=3,max=63"`
	BusinessCategory string  `json:"business_category" binding:"required"`
	Description      *string `json:"description" binding:"omitempty,max=1000"`
	Currency         string  `json:"currency" binding:"omitempty,len=3"`
	Timezone         string  `json:"timezone" binding:"omitempty,max=64"`
	ThemePreset      string  `json:"theme_preset" binding:"omitempty"`
	PrimaryColor     string  `json:"primary_color" binding:"omitempty"`
	AccentColor      string  `json:"accent_color" binding:"omitempty"`
}

type updateOrgRequest struct {
	Name             *string `json:"name" binding:"omitempty,min=2,max=160"`
	BusinessCategory *string `json:"business_category" binding:"omitempty"`
	Description      *string `json:"description" binding:"omitempty,max=1000"`
	LogoKey          *string `json:"logo_key" binding:"omitempty"`
	Currency         *string `json:"currency" binding:"omitempty,len=3"`
	Timezone         *string `json:"timezone" binding:"omitempty,max=64"`
}

type orgResponse struct {
	ID               int64     `json:"id"`
	Slug             string    `json:"slug"`
	Name             string    `json:"name"`
	BusinessCategory string    `json:"business_category"`
	Description      *string   `json:"description,omitempty"`
	LogoKey          *string   `json:"logo_key,omitempty"`
	LogoURL          *string   `json:"logo_url,omitempty"`
	Currency         string    `json:"currency"`
	Timezone         string    `json:"timezone"`
	IsActive         bool      `json:"is_active"`
	Role             string    `json:"role,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func toOrgResponse(o *domain.Organization) orgResponse {
	return orgResponse{
		ID:               o.ID,
		Slug:             o.Slug,
		Name:             o.Name,
		BusinessCategory: o.BusinessCategory,
		Description:      o.Description,
		LogoKey:          o.LogoKey,
		LogoURL:          o.ResolvedLogoURL,
		Currency:         o.Currency,
		Timezone:         o.Timezone,
		IsActive:         o.IsActive,
		Role:             o.Role,
		CreatedAt:        o.CreatedAt,
		UpdatedAt:        o.UpdatedAt,
	}
}

func (h *OrganizationHandler) Create(c *gin.Context) {
	var req createOrgRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}

	userID := c.GetInt64(enums.ContextKeyUserID)
	org, err := h.svc.Create(c.Request.Context(), userID, domain.CreateOrgInput{
		Name:             req.Name,
		Slug:             req.Slug,
		BusinessCategory: req.BusinessCategory,
		Description:      req.Description,
		Currency:         req.Currency,
		Timezone:         req.Timezone,
		ThemePreset:      req.ThemePreset,
		PrimaryColor:     req.PrimaryColor,
		AccentColor:      req.AccentColor,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	handleSuccess(c, http.StatusCreated, toOrgResponse(org))
}

func (h *OrganizationHandler) List(c *gin.Context) {
	userID := c.GetInt64(enums.ContextKeyUserID)
	orgs, err := h.svc.ListByUser(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}

	out := make([]orgResponse, len(orgs))
	for i := range orgs {
		out[i] = toOrgResponse(&orgs[i])
	}
	handleSuccess(c, http.StatusOK, out)
}

func (h *OrganizationHandler) Get(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	org, err := h.svc.GetByID(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	org.Role = c.GetString(enums.ContextKeyOrgRole)
	handleSuccess(c, http.StatusOK, toOrgResponse(org))
}

func (h *OrganizationHandler) Update(c *gin.Context) {
	var req updateOrgRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}

	orgID := c.GetInt64(enums.ContextKeyOrgID)
	org, err := h.svc.Update(c.Request.Context(), orgID, domain.UpdateOrgPatch{
		Name:             req.Name,
		BusinessCategory: req.BusinessCategory,
		Description:      req.Description,
		LogoKey:          req.LogoKey,
		Currency:         req.Currency,
		Timezone:         req.Timezone,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	handleSuccess(c, http.StatusOK, toOrgResponse(org))
}

func (h *OrganizationHandler) UploadLogo(c *gin.Context) {
	fileHeader, err := c.FormFile(enums.FormFieldImage)
	if err != nil {
		handleError(c, domain.ErrImageRequired)
		return
	}
	if fileHeader.Size > enums.MaxLogoImageBytes {
		handleError(c, domain.ErrLogoImageTooLarge)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, enums.MaxLogoImageBytes+1))
	if err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}

	orgID := c.GetInt64(enums.ContextKeyOrgID)
	uploaded, err := h.svc.UploadLogo(c.Request.Context(), orgID, data)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, uploadedMediaDTO{
		ImageKey: uploaded.ImageKey,
		ImageURL: uploaded.ImageURL,
	})
}
