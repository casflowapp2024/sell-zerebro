package service

import (
	"context"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/jackc/pgx/v5"
)

type OrganizationService struct {
	orgRepo        port.OrganizationRepository
	authRepo       port.AuthRepository
	storefrontRepo port.StorefrontRepository
	storage        port.ObjectStorage
	txManager      port.TransactionManager
}

func NewOrganizationService(
	orgRepo port.OrganizationRepository,
	authRepo port.AuthRepository,
	storefrontRepo port.StorefrontRepository,
	storage port.ObjectStorage,
	txManager port.TransactionManager,
) *OrganizationService {
	return &OrganizationService{
		orgRepo:        orgRepo,
		authRepo:       authRepo,
		storefrontRepo: storefrontRepo,
		storage:        storage,
		txManager:      txManager,
	}
}

func (s *OrganizationService) Create(ctx context.Context, userID int64, input domain.CreateOrgInput) (*domain.Organization, error) {
	org := &domain.Organization{
		Name:             input.Name,
		Slug:             input.Slug,
		BusinessCategory: input.BusinessCategory,
		Description:      input.Description,
		Currency:         input.Currency,
		Timezone:         input.Timezone,
		CreatedBy:        userID,
	}
	org.ApplyDefaults()
	org.Normalize()
	if err := org.Validate(); err != nil {
		return nil, err
	}

	var created *domain.Organization
	err := s.txManager.WithTransaction(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		created, err = s.orgRepo.CreateTrx(ctx, tx, org)
		if err != nil {
			return err
		}

		if _, err := s.orgRepo.AddMemberTrx(ctx, tx, &domain.OrgMember{
			OrgID:  created.ID,
			UserID: userID,
			Role:   enums.RoleOwner,
		}); err != nil {
			return err
		}

		sf := domain.DefaultStorefrontConfig(created.ID, created.Name, created.BusinessCategory)
		if input.ThemePreset != "" {
			sf.ThemePreset = input.ThemePreset
		}
		if input.PrimaryColor != "" {
			sf.Colors.Primary = input.PrimaryColor
		}
		if input.AccentColor != "" {
			sf.Colors.Accent = input.AccentColor
		}
		sf.Normalize()
		if err := sf.Validate(); err != nil {
			return err
		}

		if _, err := s.storefrontRepo.UpsertTrx(ctx, tx, &sf); err != nil {
			return err
		}

		return s.authRepo.MarkOnboardingCompleteTrx(ctx, tx, userID)
	})
	if err != nil {
		return nil, err
	}

	created.Role = enums.RoleOwner
	return created, nil
}

func (s *OrganizationService) ListByUser(ctx context.Context, userID int64) (domain.Organizations, error) {
	orgs, err := s.orgRepo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range orgs {
		s.resolveLogoURL(&orgs[i])
	}
	return orgs, nil
}

func (s *OrganizationService) GetByID(ctx context.Context, orgID int64) (*domain.Organization, error) {
	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return nil, err
	}
	s.resolveLogoURL(org)
	return org, nil
}

func (s *OrganizationService) Update(ctx context.Context, orgID int64, patch domain.UpdateOrgPatch) (*domain.Organization, error) {
	existing, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return nil, err
	}

	existing.ApplyPatch(patch)
	existing.Normalize()
	if err := existing.Validate(); err != nil {
		return nil, err
	}

	updated, err := s.orgRepo.Update(ctx, existing)
	if err != nil {
		return nil, err
	}
	s.resolveLogoURL(updated)
	return updated, nil
}

func (s *OrganizationService) ResolveMemberRole(ctx context.Context, orgID, userID int64) (string, error) {
	return s.orgRepo.GetMemberRole(ctx, orgID, userID)
}

func (s *OrganizationService) UploadLogo(ctx context.Context, orgID int64, data []byte) (*domain.UploadedMedia, error) {
	key, contentType, err := domain.PrepareImageUpload(orgID, data, enums.ImageKindLogo)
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

func (s *OrganizationService) resolveLogoURL(org *domain.Organization) {
	if s.storage == nil || org.LogoKey == nil || *org.LogoKey == "" {
		return
	}
	u := s.storage.ResolvePublicURL(*org.LogoKey, enums.PresignedURLExpiryHours*time.Hour)
	if u != "" {
		org.ResolvedLogoURL = &u
	}
}
