package port

import (
	"context"

	"zerebro/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

type CatalogRepository interface {
	// Categories
	CreateCategory(ctx context.Context, c *domain.ProductCategory) (*domain.ProductCategory, error)
	ListCategories(ctx context.Context, orgID int64, activeOnly bool) (domain.ProductCategories, error)
	UpdateCategory(ctx context.Context, c *domain.ProductCategory) (*domain.ProductCategory, error)
	DeleteCategory(ctx context.Context, orgID, categoryID int64) error

	// Products (transactional writes for variants + stock + modifiers)
	CreateProductTrx(ctx context.Context, tx pgx.Tx, p *domain.Product) (*domain.Product, error)
	UpdateProductTrx(ctx context.Context, tx pgx.Tx, p *domain.Product) (*domain.Product, error)
	ReplaceVariantsTrx(ctx context.Context, tx pgx.Tx, orgID, productID int64, variants domain.ProductVariants) (domain.ProductVariants, error)
	ReplaceModifierGroupsTrx(ctx context.Context, tx pgx.Tx, orgID, productID int64, groups domain.ModifierGroups) (domain.ModifierGroups, error)
	ListProducts(ctx context.Context, orgID int64, filters domain.ProductFilters) (domain.Products, error)
	GetProductByID(ctx context.Context, orgID, productID int64) (*domain.Product, error)
	GetProductBySlug(ctx context.Context, orgID int64, slug string) (*domain.Product, error)
	DeleteProduct(ctx context.Context, orgID, productID int64) error

	// Google Sheets links, one per org+entity
	UpsertSheetLink(ctx context.Context, link *domain.CatalogSheetLink) (*domain.CatalogSheetLink, error)
	ListSheetLinks(ctx context.Context, orgID int64) ([]domain.CatalogSheetLink, error)
	DeleteSheetLink(ctx context.Context, orgID int64, entity string) error
}

type CatalogService interface {
	CreateCategory(ctx context.Context, orgID int64, c domain.ProductCategory) (*domain.ProductCategory, error)
	ListCategories(ctx context.Context, orgID int64, activeOnly bool) (domain.ProductCategories, error)
	UpdateCategory(ctx context.Context, orgID, categoryID int64, c domain.ProductCategory) (*domain.ProductCategory, error)
	DeleteCategory(ctx context.Context, orgID, categoryID int64) error

	CreateProduct(ctx context.Context, orgID int64, p domain.Product) (*domain.Product, error)
	ListProducts(ctx context.Context, orgID int64, filters domain.ProductFilters) (domain.Products, error)
	GetProductByID(ctx context.Context, orgID, productID int64) (*domain.Product, error)
	UpdateProduct(ctx context.Context, orgID, productID int64, p domain.Product) (*domain.Product, error)
	DeleteProduct(ctx context.Context, orgID, productID int64) error
	UploadProductImage(ctx context.Context, orgID int64, data []byte) (*domain.UploadedMedia, error)

	// Public Storefront catalog reads by store slug
	GetPublicCatalog(ctx context.Context, storeSlug string, search string) (domain.ProductCategories, domain.Products, error)
	GetPublicProduct(ctx context.Context, storeSlug, productSlug string) (*domain.Product, error)

	// Google Sheets links
	PreviewSheet(ctx context.Context, sheetURL string) ([][]string, error)
	SaveSheetLink(ctx context.Context, orgID int64, entity, sheetURL string) (*domain.CatalogSheetLink, error)
	ListSheetLinks(ctx context.Context, orgID int64) ([]domain.CatalogSheetLink, error)
	DeleteSheetLink(ctx context.Context, orgID int64, entity string) error
}
