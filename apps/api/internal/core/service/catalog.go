package service

import (
	"context"
	"errors"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/jackc/pgx/v5"
)

type CatalogService struct {
	catalogRepo    port.CatalogRepository
	orgRepo        port.OrganizationRepository
	storefrontRepo port.StorefrontRepository
	storage        port.ObjectStorage
	sheetFetcher   port.SheetFetcher
	txManager      port.TransactionManager
}

func NewCatalogService(
	catalogRepo port.CatalogRepository,
	orgRepo port.OrganizationRepository,
	storefrontRepo port.StorefrontRepository,
	storage port.ObjectStorage,
	sheetFetcher port.SheetFetcher,
	txManager port.TransactionManager,
) *CatalogService {
	return &CatalogService{
		catalogRepo:    catalogRepo,
		orgRepo:        orgRepo,
		storefrontRepo: storefrontRepo,
		storage:        storage,
		sheetFetcher:   sheetFetcher,
		txManager:      txManager,
	}
}

func (s *CatalogService) CreateCategory(ctx context.Context, orgID int64, c domain.ProductCategory) (*domain.ProductCategory, error) {
	c.OrgID = orgID
	c.Normalize()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return s.catalogRepo.CreateCategory(ctx, &c)
}

func (s *CatalogService) ListCategories(ctx context.Context, orgID int64, activeOnly bool) (domain.ProductCategories, error) {
	return s.catalogRepo.ListCategories(ctx, orgID, activeOnly)
}

func (s *CatalogService) UpdateCategory(ctx context.Context, orgID, categoryID int64, c domain.ProductCategory) (*domain.ProductCategory, error) {
	c.ID = categoryID
	c.OrgID = orgID
	c.Normalize()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return s.catalogRepo.UpdateCategory(ctx, &c)
}

func (s *CatalogService) DeleteCategory(ctx context.Context, orgID, categoryID int64) error {
	return s.catalogRepo.DeleteCategory(ctx, orgID, categoryID)
}

func (s *CatalogService) CreateProduct(ctx context.Context, orgID int64, p domain.Product) (*domain.Product, error) {
	p.OrgID = orgID
	p.Normalize()
	if err := p.Validate(); err != nil {
		return nil, err
	}

	var created *domain.Product
	err := s.txManager.WithTransaction(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		created, err = s.catalogRepo.CreateProductTrx(ctx, tx, &p)
		if err != nil {
			return err
		}
		created.Variants, err = s.catalogRepo.ReplaceVariantsTrx(ctx, tx, orgID, created.ID, p.Variants)
		if err != nil {
			return err
		}
		created.ModifierGroups, err = s.catalogRepo.ReplaceModifierGroupsTrx(ctx, tx, orgID, created.ID, p.ModifierGroups)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.resolveProductImage(created)
	return created, nil
}

func (s *CatalogService) ListProducts(ctx context.Context, orgID int64, filters domain.ProductFilters) (domain.Products, error) {
	products, err := s.catalogRepo.ListProducts(ctx, orgID, filters)
	if err != nil {
		return nil, err
	}
	for i := range products {
		s.resolveProductImage(&products[i])
	}
	return products, nil
}

func (s *CatalogService) GetProductByID(ctx context.Context, orgID, productID int64) (*domain.Product, error) {
	p, err := s.catalogRepo.GetProductByID(ctx, orgID, productID)
	if err != nil {
		return nil, err
	}
	s.resolveProductImage(p)
	return p, nil
}

func (s *CatalogService) UpdateProduct(ctx context.Context, orgID, productID int64, p domain.Product) (*domain.Product, error) {
	p.ID = productID
	p.OrgID = orgID
	p.Normalize()
	if err := p.Validate(); err != nil {
		return nil, err
	}

	var updated *domain.Product
	err := s.txManager.WithTransaction(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		updated, err = s.catalogRepo.UpdateProductTrx(ctx, tx, &p)
		if err != nil {
			return err
		}
		updated.Variants, err = s.catalogRepo.ReplaceVariantsTrx(ctx, tx, orgID, updated.ID, p.Variants)
		if err != nil {
			return err
		}
		updated.ModifierGroups, err = s.catalogRepo.ReplaceModifierGroupsTrx(ctx, tx, orgID, updated.ID, p.ModifierGroups)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.resolveProductImage(updated)
	return updated, nil
}

func (s *CatalogService) DeleteProduct(ctx context.Context, orgID, productID int64) error {
	return s.catalogRepo.DeleteProduct(ctx, orgID, productID)
}

func (s *CatalogService) UploadProductImage(ctx context.Context, orgID int64, data []byte) (*domain.UploadedMedia, error) {
	key, contentType, err := domain.PrepareProductImageUpload(orgID, data)
	if err != nil {
		return nil, err
	}
	if s.storage == nil {
		return nil, domain.ErrStorageNotConfigured
	}
	if err := s.storage.PutObject(ctx, key, contentType, data); err != nil {
		return nil, err
	}
	return &domain.UploadedMedia{
		ImageKey: key,
		ImageURL: s.storage.ResolvePublicURL(key, enums.PresignedURLExpiryHours*time.Hour),
	}, nil
}

func (s *CatalogService) GetPublicCatalog(ctx context.Context, storeSlug string, search string) (domain.ProductCategories, domain.Products, error) {
	org, err := s.orgRepo.GetBySlug(ctx, domain.NormalizeSlug(storeSlug))
	if err != nil {
		return nil, nil, err
	}
	if err := s.ensurePublished(ctx, org.ID); err != nil {
		return nil, nil, err
	}

	categories, err := s.catalogRepo.ListCategories(ctx, org.ID, true)
	if err != nil {
		return nil, nil, err
	}

	products, err := s.ListProducts(ctx, org.ID, domain.ProductFilters{
		Search:     search,
		ActiveOnly: true,
	})
	if err != nil {
		return nil, nil, err
	}

	now := time.Now().UTC()
	active := products.WithActiveVariantsOnly()
	withPromos := make(domain.Products, len(active))
	for i, p := range active {
		// A product the merchant has not deactivated can still have every one of its
		// variants turned off individually (e.g. the only size it comes in). It has
		// nothing sellable left, so it must not appear in the public storefront.
		withPromos[i] = p.WithResolvedPromotion(now, org.Timezone)
	}
	return categories, withPromos, nil
}

func (s *CatalogService) GetPublicProduct(ctx context.Context, storeSlug, productSlug string) (*domain.Product, error) {
	org, err := s.orgRepo.GetBySlug(ctx, domain.NormalizeSlug(storeSlug))
	if err != nil {
		return nil, err
	}
	if err := s.ensurePublished(ctx, org.ID); err != nil {
		return nil, err
	}
	p, err := s.catalogRepo.GetProductBySlug(ctx, org.ID, domain.SlugifyText(productSlug))
	if err != nil {
		return nil, err
	}
	withActive := p.WithActiveVariantsOnly()
	if len(withActive.Variants) == 0 {
		// Every variant of this product is individually turned off: there is nothing
		// left to sell, so a direct link behaves exactly like a deleted product.
		return nil, domain.ErrProductNotFound
	}
	withActive = withActive.WithResolvedPromotion(time.Now().UTC(), org.Timezone)
	s.resolveProductImage(&withActive)
	return &withActive, nil
}

// ensurePublished blocks every public catalog read once the owner unpublishes the
// store: GET /public/stores/:slug itself degrades to a maintenance summary instead of
// erroring (see StorefrontService.GetMaintenanceInfoBySlug), but the WhatsApp agent and
// any direct API caller hit these catalog endpoints too, and the owner is explicitly
// told that unpublishing also stops WhatsApp sales. Without this check that promise
// would be false.
func (s *CatalogService) ensurePublished(ctx context.Context, orgID int64) error {
	sf, err := s.storefrontRepo.GetByOrgID(ctx, orgID)
	if err != nil {
		return err
	}
	if !sf.IsPublished {
		return domain.ErrStorefrontUnpublished
	}
	return nil
}

func (s *CatalogService) resolveProductImage(p *domain.Product) {
	if s.storage == nil || p.ImageKey == nil || *p.ImageKey == "" {
		return
	}
	u := s.storage.ResolvePublicURL(*p.ImageKey, enums.PresignedURLExpiryHours*time.Hour)
	if u != "" {
		p.ResolvedImageURL = &u
	}
}

// ======================== Google Sheets Links ========================

// PreviewSheet fetches a sheet's raw rows without saving anything, so the dashboard
// can run them through the same row-by-row validation it already uses for an
// uploaded file before the owner commits to importing.
func (s *CatalogService) PreviewSheet(ctx context.Context, sheetURL string) ([][]string, error) {
	sheetID, gid, err := domain.ParseGoogleSheetURL(sheetURL)
	if err != nil {
		return nil, err
	}
	if s.sheetFetcher == nil {
		return nil, domain.ErrSheetNotAccessible
	}
	return s.sheetFetcher.FetchCSV(ctx, sheetID, gid)
}

// SaveSheetLink both remembers a sheet's URL and re-syncs it: saving a link and
// "Volver a sincronizar" are the same operation, since re-syncing just means saving
// the already-known URL again and recording whether this attempt worked.
func (s *CatalogService) SaveSheetLink(ctx context.Context, orgID int64, entity, sheetURL string) (*domain.CatalogSheetLink, error) {
	if _, ok := enums.ValidSheetLinkEntities[entity]; !ok {
		return nil, domain.ErrBadInput
	}
	sheetID, gid, err := domain.ParseGoogleSheetURL(sheetURL)
	if err != nil {
		return nil, err
	}

	link := &domain.CatalogSheetLink{
		OrgID:    orgID,
		Entity:   entity,
		SheetURL: sheetURL,
		SheetID:  sheetID,
		GID:      gid,
	}

	if s.sheetFetcher == nil {
		msg := sheetSyncErrorMessage(domain.ErrSheetNotAccessible)
		link.LastError = &msg
		return s.catalogRepo.UpsertSheetLink(ctx, link)
	}

	rows, fetchErr := s.sheetFetcher.FetchCSV(ctx, sheetID, gid)
	if fetchErr != nil {
		msg := sheetSyncErrorMessage(fetchErr)
		link.LastError = &msg
		return s.catalogRepo.UpsertSheetLink(ctx, link)
	}

	now := time.Now().UTC()
	// Rows include the header; report how many data rows the owner will actually see.
	rowCount := len(rows)
	if rowCount > 0 {
		rowCount--
	}
	link.LastSyncedAt = &now
	link.LastRowCount = &rowCount
	return s.catalogRepo.UpsertSheetLink(ctx, link)
}

func (s *CatalogService) ListSheetLinks(ctx context.Context, orgID int64) ([]domain.CatalogSheetLink, error) {
	return s.catalogRepo.ListSheetLinks(ctx, orgID)
}

func (s *CatalogService) DeleteSheetLink(ctx context.Context, orgID int64, entity string) error {
	return s.catalogRepo.DeleteSheetLink(ctx, orgID, entity)
}

// sheetSyncErrorMessage renders a Spanish message for persisting alongside a failed
// sync. It deliberately does not reuse internal/mappers (that package is consumed
// only by the HTTP layer when translating a response's top-level error) because this
// message is stored data, not a response being built right now.
func sheetSyncErrorMessage(err error) string {
	switch {
	case errors.Is(err, domain.ErrSheetTooLarge):
		return "La hoja es demasiado grande para importarla."
	case errors.Is(err, domain.ErrSheetNotAccessible):
		fallthrough
	default:
		return "No pudimos leer la hoja. Compártela como \"Cualquier persona con el enlace\" y vuelve a intentar."
	}
}
