package port

import (
	"context"

	"zerebro/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

type DeliveryZoneRepository interface {
	CreateTrx(ctx context.Context, tx pgx.Tx, z *domain.DeliveryZone) (*domain.DeliveryZone, error)
	UpdateTrx(ctx context.Context, tx pgx.Tx, z *domain.DeliveryZone) (*domain.DeliveryZone, error)
	ReplaceAliasesTrx(ctx context.Context, tx pgx.Tx, orgID, zoneID int64, aliases []string) error
	ListByOrgID(ctx context.Context, orgID int64, activeOnly bool) (domain.DeliveryZones, error)
	Delete(ctx context.Context, orgID, zoneID int64) error
}

type DeliveryZoneService interface {
	Create(ctx context.Context, orgID int64, z domain.DeliveryZone) (*domain.DeliveryZone, error)
	List(ctx context.Context, orgID int64, activeOnly bool) (domain.DeliveryZones, error)
	Update(ctx context.Context, orgID, zoneID int64, z domain.DeliveryZone) (*domain.DeliveryZone, error)
	Delete(ctx context.Context, orgID, zoneID int64) error
	ListPublicByStoreSlug(ctx context.Context, storeSlug string) (domain.DeliveryZones, error)
}
