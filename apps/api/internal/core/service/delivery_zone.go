package service

import (
	"context"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"

	"github.com/jackc/pgx/v5"
)

type DeliveryZoneService struct {
	zoneRepo  port.DeliveryZoneRepository
	orgRepo   port.OrganizationRepository
	txManager port.TransactionManager
}

func NewDeliveryZoneService(
	zoneRepo port.DeliveryZoneRepository,
	orgRepo port.OrganizationRepository,
	txManager port.TransactionManager,
) *DeliveryZoneService {
	return &DeliveryZoneService{
		zoneRepo:  zoneRepo,
		orgRepo:   orgRepo,
		txManager: txManager,
	}
}

func (s *DeliveryZoneService) Create(ctx context.Context, orgID int64, z domain.DeliveryZone) (*domain.DeliveryZone, error) {
	z.OrgID = orgID
	z.Normalize()
	if err := z.Validate(); err != nil {
		return nil, err
	}

	var created *domain.DeliveryZone
	err := s.txManager.WithTransaction(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		created, err = s.zoneRepo.CreateTrx(ctx, tx, &z)
		if err != nil {
			return err
		}
		if err := s.zoneRepo.ReplaceAliasesTrx(ctx, tx, orgID, created.ID, z.Aliases); err != nil {
			return err
		}
		created.Aliases = z.Aliases
		return nil
	})
	return created, err
}

func (s *DeliveryZoneService) List(ctx context.Context, orgID int64, activeOnly bool) (domain.DeliveryZones, error) {
	return s.zoneRepo.ListByOrgID(ctx, orgID, activeOnly)
}

func (s *DeliveryZoneService) Update(ctx context.Context, orgID, zoneID int64, z domain.DeliveryZone) (*domain.DeliveryZone, error) {
	z.ID = zoneID
	z.OrgID = orgID
	z.Normalize()
	if err := z.Validate(); err != nil {
		return nil, err
	}

	var updated *domain.DeliveryZone
	err := s.txManager.WithTransaction(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		updated, err = s.zoneRepo.UpdateTrx(ctx, tx, &z)
		if err != nil {
			return err
		}
		if err := s.zoneRepo.ReplaceAliasesTrx(ctx, tx, orgID, updated.ID, z.Aliases); err != nil {
			return err
		}
		updated.Aliases = z.Aliases
		return nil
	})
	return updated, err
}

func (s *DeliveryZoneService) Delete(ctx context.Context, orgID, zoneID int64) error {
	return s.zoneRepo.Delete(ctx, orgID, zoneID)
}

func (s *DeliveryZoneService) ListPublicByStoreSlug(ctx context.Context, storeSlug string) (domain.DeliveryZones, error) {
	org, err := s.orgRepo.GetBySlug(ctx, domain.NormalizeSlug(storeSlug))
	if err != nil {
		return nil, err
	}
	return s.zoneRepo.ListByOrgID(ctx, org.ID, true)
}
