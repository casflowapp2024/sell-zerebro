package httphandler

import (
	"io"
	"net/http"
	"strconv"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/gin-gonic/gin"
)

type CatalogHandler struct {
	svc port.CatalogService
}

func NewCatalogHandler(svc port.CatalogService) *CatalogHandler {
	return &CatalogHandler{svc: svc}
}

type categoryDTO struct {
	ID          int64      `json:"id,omitempty"`
	Name        string     `json:"name" binding:"required,min=1,max=120"`
	Description *string    `json:"description,omitempty"`
	Position    int        `json:"position"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   *time.Time `json:"created_at,omitempty"`
}

type variantDTO struct {
	ID                int64             `json:"id,omitempty"`
	SKU               *string           `json:"sku,omitempty"`
	Label             string            `json:"label"`
	Attributes        map[string]string `json:"attributes,omitempty"`
	Price             float64           `json:"price" binding:"gte=0"`
	OriginalPrice     *float64          `json:"original_price,omitempty"`
	ImageKey          *string           `json:"image_key,omitempty"`
	IsActive          bool              `json:"is_active"`
	Quantity          int               `json:"quantity"`
	Reserved          int               `json:"reserved,omitempty"`
	LowStockThreshold int               `json:"low_stock_threshold"`
	TrackInventory    bool              `json:"track_inventory"`
	// Public-read-only, never accepted on write: the price after the product's
	// active promotion and its badge label, both resolved server-side so the
	// storefront never computes a discount on its own.
	EffectivePrice *float64 `json:"effective_price,omitempty"`
	PromoLabel     string   `json:"promo_label,omitempty"`
}

type modifierDTO struct {
	ID         int64   `json:"id,omitempty"`
	Name       string  `json:"name" binding:"required"`
	PriceDelta float64 `json:"price_delta"`
	IsActive   bool    `json:"is_active"`
}

type modifierGroupDTO struct {
	ID         int64         `json:"id,omitempty"`
	Name       string        `json:"name" binding:"required"`
	MinSelect  int           `json:"min_select"`
	MaxSelect  int           `json:"max_select"`
	IsRequired bool          `json:"is_required"`
	Modifiers  []modifierDTO `json:"modifiers"`
}

type productDTO struct {
	ID             int64                   `json:"id,omitempty"`
	CategoryID     *int64                  `json:"category_id,omitempty"`
	CategoryName   string                  `json:"category_name,omitempty"`
	Slug           string                  `json:"slug,omitempty"`
	Name           string                  `json:"name" binding:"required,min=1,max=180"`
	Description    *string                 `json:"description,omitempty"`
	ImageKey       *string                 `json:"image_key,omitempty"`
	ImageURL       *string                 `json:"image_url,omitempty"`
	ProductType    string                  `json:"product_type"`
	DigitalAsset   domain.DigitalAsset     `json:"digital_asset"`
	IsActive       bool                    `json:"is_active"`
	IsFeatured     bool                    `json:"is_featured"`
	IsSplittable   bool                    `json:"is_splittable"`
	Tags           []string                `json:"tags"`
	Promotion      domain.ProductPromotion `json:"promotion"`
	Position       int                     `json:"position"`
	Variants       []variantDTO            `json:"variants" binding:"required,min=1"`
	ModifierGroups []modifierGroupDTO      `json:"modifier_groups"`
	CreatedAt      *time.Time              `json:"created_at,omitempty"`
}

type uploadedMediaDTO struct {
	ImageKey string `json:"image_key"`
	ImageURL string `json:"image_url"`
}

// ======================== Category Handlers ========================

func (h *CatalogHandler) CreateCategory(c *gin.Context) {
	var req categoryDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	cat, err := h.svc.CreateCategory(c.Request.Context(), orgID, domain.ProductCategory{
		Name:        req.Name,
		Description: req.Description,
		Position:    req.Position,
		IsActive:    req.IsActive,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, toCategoryDTO(cat))
}

func (h *CatalogHandler) ListCategories(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	list, err := h.svc.ListCategories(c.Request.Context(), orgID, false)
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]categoryDTO, len(list))
	for i := range list {
		out[i] = toCategoryDTO(&list[i])
	}
	handleSuccess(c, http.StatusOK, out)
}

func (h *CatalogHandler) UpdateCategory(c *gin.Context) {
	catID, err := strconv.ParseInt(c.Param("category_id"), 10, 64)
	if err != nil || catID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	var req categoryDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	cat, err := h.svc.UpdateCategory(c.Request.Context(), orgID, catID, domain.ProductCategory{
		Name:        req.Name,
		Description: req.Description,
		Position:    req.Position,
		IsActive:    req.IsActive,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toCategoryDTO(cat))
}

func (h *CatalogHandler) DeleteCategory(c *gin.Context) {
	catID, err := strconv.ParseInt(c.Param("category_id"), 10, 64)
	if err != nil || catID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	if err := h.svc.DeleteCategory(c.Request.Context(), orgID, catID); err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, gin.H{"deleted": true})
}

// ======================== Product Handlers ========================

func (h *CatalogHandler) CreateProduct(c *gin.Context) {
	var req productDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	prod, err := h.svc.CreateProduct(c.Request.Context(), orgID, fromProductDTO(req))
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, toProductDTO(prod))
}

func (h *CatalogHandler) ListProducts(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	var catID *int64
	if raw := c.Query("category_id"); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
			catID = &id
		}
	}
	list, err := h.svc.ListProducts(c.Request.Context(), orgID, domain.ProductFilters{
		CategoryID: catID,
		Search:     c.Query("q"),
	})
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]productDTO, len(list))
	for i := range list {
		out[i] = toProductDTO(&list[i])
	}
	handleSuccess(c, http.StatusOK, out)
}

func (h *CatalogHandler) GetProduct(c *gin.Context) {
	prodID, err := strconv.ParseInt(c.Param("product_id"), 10, 64)
	if err != nil || prodID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	prod, err := h.svc.GetProductByID(c.Request.Context(), orgID, prodID)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toProductDTO(prod))
}

func (h *CatalogHandler) UpdateProduct(c *gin.Context) {
	prodID, err := strconv.ParseInt(c.Param("product_id"), 10, 64)
	if err != nil || prodID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	var req productDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	prod, err := h.svc.UpdateProduct(c.Request.Context(), orgID, prodID, fromProductDTO(req))
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toProductDTO(prod))
}

func (h *CatalogHandler) DeleteProduct(c *gin.Context) {
	prodID, err := strconv.ParseInt(c.Param("product_id"), 10, 64)
	if err != nil || prodID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	if err := h.svc.DeleteProduct(c.Request.Context(), orgID, prodID); err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, gin.H{"deleted": true})
}

func (h *CatalogHandler) UploadProductImage(c *gin.Context) {
	fileHeader, err := c.FormFile(enums.FormFieldProductImage)
	if err != nil {
		handleError(c, domain.ErrImageRequired)
		return
	}
	if fileHeader.Size > enums.MaxProductImageBytes {
		handleError(c, domain.ErrImageTooLarge)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, enums.MaxProductImageBytes+1))
	if err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}

	orgID := c.GetInt64(enums.ContextKeyOrgID)
	uploaded, err := h.svc.UploadProductImage(c.Request.Context(), orgID, data)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, uploadedMediaDTO{
		ImageKey: uploaded.ImageKey,
		ImageURL: uploaded.ImageURL,
	})
}

// ======================== Public Storefront Catalog ========================

func (h *CatalogHandler) GetPublicCatalog(c *gin.Context) {
	slug := c.Param("slug")
	categories, products, err := h.svc.GetPublicCatalog(c.Request.Context(), slug, c.Query("q"))
	if err != nil {
		handleError(c, err)
		return
	}

	catOut := make([]categoryDTO, len(categories))
	for i := range categories {
		catOut[i] = toCategoryDTO(&categories[i])
	}
	prodOut := make([]productDTO, len(products))
	for i := range products {
		prodOut[i] = toProductDTO(&products[i])
	}
	handleSuccess(c, http.StatusOK, gin.H{
		"categories": catOut,
		"products":   prodOut,
	})
}

func (h *CatalogHandler) GetPublicProduct(c *gin.Context) {
	storeSlug := c.Param("slug")
	prodSlug := c.Param("product_slug")
	prod, err := h.svc.GetPublicProduct(c.Request.Context(), storeSlug, prodSlug)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toProductDTO(prod))
}

// ======================== Mappers ========================

func toCategoryDTO(c *domain.ProductCategory) categoryDTO {
	t := c.CreatedAt
	return categoryDTO{
		ID:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		Position:    c.Position,
		IsActive:    c.IsActive,
		CreatedAt:   &t,
	}
}

func fromProductDTO(req productDTO) domain.Product {
	variants := make(domain.ProductVariants, len(req.Variants))
	for i, v := range req.Variants {
		variants[i] = domain.ProductVariant{
			SKU:           v.SKU,
			Label:         v.Label,
			Attributes:    v.Attributes,
			Price:         v.Price,
			OriginalPrice: v.OriginalPrice,
			ImageKey:      v.ImageKey,
			IsActive:      v.IsActive,
			Stock: domain.VariantStock{
				Quantity:          v.Quantity,
				LowStockThreshold: v.LowStockThreshold,
				TrackInventory:    v.TrackInventory,
			},
		}
	}

	groups := make(domain.ModifierGroups, len(req.ModifierGroups))
	for i, g := range req.ModifierGroups {
		mods := make([]domain.Modifier, len(g.Modifiers))
		for j, m := range g.Modifiers {
			mods[j] = domain.Modifier{
				Name:       m.Name,
				PriceDelta: m.PriceDelta,
				IsActive:   m.IsActive,
			}
		}
		groups[i] = domain.ModifierGroup{
			Name:       g.Name,
			MinSelect:  g.MinSelect,
			MaxSelect:  g.MaxSelect,
			IsRequired: g.IsRequired,
			Modifiers:  mods,
		}
	}

	return domain.Product{
		CategoryID:     req.CategoryID,
		Slug:           req.Slug,
		Name:           req.Name,
		Description:    req.Description,
		ImageKey:       req.ImageKey,
		ProductType:    req.ProductType,
		DigitalAsset:   req.DigitalAsset,
		IsActive:       req.IsActive,
		IsFeatured:     req.IsFeatured,
		IsSplittable:   req.IsSplittable,
		Tags:           req.Tags,
		Promotion:      req.Promotion,
		Position:       req.Position,
		Variants:       variants,
		ModifierGroups: groups,
	}
}

func toProductDTO(p *domain.Product) productDTO {
	variants := make([]variantDTO, len(p.Variants))
	for i, v := range p.Variants {
		variants[i] = variantDTO{
			ID:                v.ID,
			SKU:               v.SKU,
			Label:             v.Label,
			Attributes:        v.Attributes,
			Price:             v.Price,
			OriginalPrice:     v.OriginalPrice,
			ImageKey:          v.ImageKey,
			IsActive:          v.IsActive,
			Quantity:          v.Stock.Quantity,
			Reserved:          v.Stock.Reserved,
			LowStockThreshold: v.Stock.LowStockThreshold,
			TrackInventory:    v.Stock.TrackInventory,
			EffectivePrice:    v.ResolvedEffectivePrice,
			PromoLabel:        v.ResolvedPromoLabel,
		}
	}

	groups := make([]modifierGroupDTO, len(p.ModifierGroups))
	for i, g := range p.ModifierGroups {
		mods := make([]modifierDTO, len(g.Modifiers))
		for j, m := range g.Modifiers {
			mods[j] = modifierDTO{
				ID:         m.ID,
				Name:       m.Name,
				PriceDelta: m.PriceDelta,
				IsActive:   m.IsActive,
			}
		}
		groups[i] = modifierGroupDTO{
			ID:         g.ID,
			Name:       g.Name,
			MinSelect:  g.MinSelect,
			MaxSelect:  g.MaxSelect,
			IsRequired: g.IsRequired,
			Modifiers:  mods,
		}
	}

	t := p.CreatedAt
	return productDTO{
		ID:             p.ID,
		CategoryID:     p.CategoryID,
		CategoryName:   p.CategoryName,
		Slug:           p.Slug,
		Name:           p.Name,
		Description:    p.Description,
		ImageKey:       p.ImageKey,
		ImageURL:       p.ResolvedImageURL,
		ProductType:    p.ProductType,
		DigitalAsset:   p.DigitalAsset,
		IsActive:       p.IsActive,
		IsFeatured:     p.IsFeatured,
		IsSplittable:   p.IsSplittable,
		Tags:           p.Tags,
		Promotion:      p.Promotion,
		Position:       p.Position,
		Variants:       variants,
		ModifierGroups: groups,
		CreatedAt:      &t,
	}
}

// ======================== Google Sheets Links ========================

type previewSheetRequest struct {
	SheetURL string `json:"sheet_url" binding:"required"`
}

type saveSheetLinkRequest struct {
	Entity   string `json:"entity" binding:"required"`
	SheetURL string `json:"sheet_url" binding:"required"`
}

type sheetLinkDTO struct {
	Entity       string     `json:"entity"`
	SheetURL     string     `json:"sheet_url"`
	LastSyncedAt *time.Time `json:"last_synced_at,omitempty"`
	LastRowCount *int       `json:"last_row_count,omitempty"`
	LastError    *string    `json:"last_error,omitempty"`
}

func toSheetLinkDTO(l *domain.CatalogSheetLink) sheetLinkDTO {
	return sheetLinkDTO{
		Entity:       l.Entity,
		SheetURL:     l.SheetURL,
		LastSyncedAt: l.LastSyncedAt,
		LastRowCount: l.LastRowCount,
		LastError:    l.LastError,
	}
}

// PreviewSheet returns a sheet's rows unparsed: the dashboard runs them through the
// same parseProductRows/parseCategoryRows/parseZoneRows it already uses for an
// uploaded file, so the backend never duplicates that validation.
func (h *CatalogHandler) PreviewSheet(c *gin.Context) {
	var req previewSheetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	rows, err := h.svc.PreviewSheet(c.Request.Context(), req.SheetURL)
	if err != nil {
		handleError(c, err)
		return
	}
	rowCount := len(rows)
	if rowCount > 0 {
		rowCount-- // header row isn't a data row
	}
	handleSuccess(c, http.StatusOK, gin.H{"rows": rows, "row_count": rowCount})
}

// SaveSheetLink both remembers a sheet's link and re-syncs it; "Volver a sincronizar"
// calls this same endpoint again with the already-known URL. A failed sync still
// returns 200 with the link's last_error populated, because saving the attempt (so
// the owner can see why it failed) is itself a success.
func (h *CatalogHandler) SaveSheetLink(c *gin.Context) {
	var req saveSheetLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	link, err := h.svc.SaveSheetLink(c.Request.Context(), orgID, req.Entity, req.SheetURL)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toSheetLinkDTO(link))
}

func (h *CatalogHandler) ListSheetLinks(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	links, err := h.svc.ListSheetLinks(c.Request.Context(), orgID)
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]sheetLinkDTO, len(links))
	for i := range links {
		out[i] = toSheetLinkDTO(&links[i])
	}
	handleSuccess(c, http.StatusOK, out)
}

func (h *CatalogHandler) DeleteSheetLink(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	if err := h.svc.DeleteSheetLink(c.Request.Context(), orgID, c.Param("entity")); err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, gin.H{"deleted": true})
}
