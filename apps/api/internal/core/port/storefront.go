package port

import (
	"context"

	"zerebro/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

type StorefrontRepository interface {
	UpsertTrx(ctx context.Context, tx pgx.Tx, cfg *domain.StorefrontConfig) (*domain.StorefrontConfig, error)
	Upsert(ctx context.Context, cfg *domain.StorefrontConfig) (*domain.StorefrontConfig, error)
	GetByOrgID(ctx context.Context, orgID int64) (*domain.StorefrontConfig, error)
	ResolveSlugByCustomDomain(ctx context.Context, customDomain string) (string, error)

	CreateCustomDomain(ctx context.Context, cd *domain.CustomDomain) (*domain.CustomDomain, error)
	ListCustomDomains(ctx context.Context, orgID int64) ([]domain.CustomDomain, error)
	GetCustomDomainByID(ctx context.Context, orgID, domainID int64) (*domain.CustomDomain, error)
	UpdateCustomDomainStatus(ctx context.Context, orgID, domainID int64, status string, verified bool) (*domain.CustomDomain, error)
	DeleteCustomDomain(ctx context.Context, orgID, domainID int64) error
}

type StorefrontService interface {
	GetByOrgID(ctx context.Context, orgID int64) (*domain.StorefrontConfig, error)
	Update(ctx context.Context, orgID int64, cfg domain.StorefrontConfig) (*domain.StorefrontConfig, error)
	UploadBanner(ctx context.Context, orgID int64, data []byte) (*domain.UploadedMedia, error)
	GetPublicBySlug(ctx context.Context, slug string) (*domain.PublicStorefront, error)
	GetMaintenanceInfoBySlug(ctx context.Context, slug string) (*domain.MaintenanceInfo, error)
	ResolveCustomDomain(ctx context.Context, host string) (string, error)

	AddCustomDomain(ctx context.Context, orgID int64, rawDomain string) (*domain.CustomDomain, error)
	ListCustomDomains(ctx context.Context, orgID int64) ([]domain.CustomDomain, error)
	VerifyCustomDomain(ctx context.Context, orgID, domainID int64) (*domain.CustomDomain, error)
	DeleteCustomDomain(ctx context.Context, orgID, domainID int64) error
}
