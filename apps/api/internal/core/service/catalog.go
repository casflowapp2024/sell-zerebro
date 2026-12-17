package service

import (
	"context"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/jackc/pgx/v5"
)

type CatalogService struct {
	catalogRepo port.CatalogRepository
	orgRepo     port.OrganizationRepository
	storage     port.ObjectStorage
	txManager   port.TransactionManager
}

func NewCatalogService(
	catalogRepo port.CatalogRepository,
	orgRepo port.OrganizationRepository,
	storage port.ObjectStorage,
	txManager port.TransactionManager,
) *CatalogService {
	return &CatalogService{
		catalogRepo: catalogRepo,
		orgRepo:     orgRepo,
		storage:     storage,
		txManager:   txManager,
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
	return categories, products, nil
}

func (s *CatalogService) GetPublicProduct(ctx context.Context, storeSlug, productSlug string) (*domain.Product, error) {
	org, err := s.orgRepo.GetBySlug(ctx, domain.NormalizeSlug(storeSlug))
	if err != nil {
		return nil, err
	}
	p, err := s.catalogRepo.GetProductBySlug(ctx, org.ID, domain.SlugifyText(productSlug))
	if err != nil {
		return nil, err
	}
	s.resolveProductImage(p)
	return p, nil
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
