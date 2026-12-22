package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"strings"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"
)

type StorefrontService struct {
	storefrontRepo port.StorefrontRepository
	orgRepo        port.OrganizationRepository
	storage        port.ObjectStorage
	rootDomain     string
}

func NewStorefrontService(
	storefrontRepo port.StorefrontRepository,
	orgRepo port.OrganizationRepository,
	storage port.ObjectStorage,
	rootDomain string,
) *StorefrontService {
	return &StorefrontService{
		storefrontRepo: storefrontRepo,
		orgRepo:        orgRepo,
		storage:        storage,
		rootDomain:     rootDomain,
	}
}

func (s *StorefrontService) GetByOrgID(ctx context.Context, orgID int64) (*domain.StorefrontConfig, error) {
	cfg, err := s.storefrontRepo.GetByOrgID(ctx, orgID)
	if err != nil {
		return nil, err
	}
	// A row saved before a section existed in enums.DefaultLayoutOrder won't have it in
	// its stored layout. Normalizing on every read (not just on write) is what lets that
	// new section appear for existing stores with no migration or owner action needed.
	cfg.Layout.Normalize()
	s.resolveBannerURL(cfg)
	return cfg, nil
}

func (s *StorefrontService) Update(ctx context.Context, orgID int64, cfg domain.StorefrontConfig) (*domain.StorefrontConfig, error) {
	cfg.OrgID = orgID
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	updated, err := s.storefrontRepo.Upsert(ctx, &cfg)
	if err != nil {
		return nil, err
	}
	s.resolveBannerURL(updated)
	return updated, nil
}

func (s *StorefrontService) UploadBanner(ctx context.Context, orgID int64, data []byte) (*domain.UploadedMedia, error) {
	key, contentType, err := domain.PrepareImageUpload(orgID, data, enums.ImageKindBanner)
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

func (s *StorefrontService) resolveBannerURL(cfg *domain.StorefrontConfig) {
	if s.storage == nil || cfg.Hero.BannerKey == "" {
		return
	}
	cfg.Hero.ResolvedBannerURL = s.storage.ResolvePublicURL(cfg.Hero.BannerKey, enums.PresignedURLExpiryHours*time.Hour)
}

func (s *StorefrontService) resolveLogoURL(org *domain.Organization) {
	if s.storage == nil || org.LogoKey == nil || *org.LogoKey == "" {
		return
	}
	u := s.storage.ResolvePublicURL(*org.LogoKey, enums.PresignedURLExpiryHours*time.Hour)
	if u != "" {
		org.ResolvedLogoURL = &u
	}
}

func (s *StorefrontService) GetPublicBySlug(ctx context.Context, slug string) (*domain.PublicStorefront, error) {
	org, err := s.orgRepo.GetBySlug(ctx, domain.NormalizeSlug(slug))
	if err != nil {
		return nil, err
	}

	cfg, err := s.storefrontRepo.GetByOrgID(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	if !cfg.IsPublished {
		return nil, domain.ErrStorefrontUnpublished
	}
	cfg.Layout.Normalize()
	s.resolveBannerURL(cfg)
	s.resolveLogoURL(org)

	now := time.Now().UTC()
	return &domain.PublicStorefront{
		Organization:  *org,
		Config:        *cfg,
		IsOpenNow:     cfg.IsOpenAt(now, org.Timezone),
		NextOpeningAt: cfg.NextOpeningAt(now, org.Timezone),
	}, nil
}

// GetMaintenanceInfoBySlug serves the reduced branding shown on an unpublished store's
// maintenance page. Deliberately separate from GetPublicBySlug, which still validates
// and errors on an unpublished store for any caller that needs the full, enforced path.
func (s *StorefrontService) GetMaintenanceInfoBySlug(ctx context.Context, slug string) (*domain.MaintenanceInfo, error) {
	org, err := s.orgRepo.GetBySlug(ctx, domain.NormalizeSlug(slug))
	if err != nil {
		return nil, err
	}
	cfg, err := s.storefrontRepo.GetByOrgID(ctx, org.ID)
	if err != nil {
		return nil, err
	}
	s.resolveLogoURL(org)

	return &domain.MaintenanceInfo{
		OrganizationName: org.Name,
		LogoURL:          org.ResolvedLogoURL,
		Colors:           cfg.Colors,
		SocialLinks:      cfg.SocialLinks,
	}, nil
}

func (s *StorefrontService) ResolveCustomDomain(ctx context.Context, host string) (string, error) {
	normalized := domain.NormalizeCustomDomain(host)
	return s.storefrontRepo.ResolveSlugByCustomDomain(ctx, normalized)
}

func (s *StorefrontService) AddCustomDomain(ctx context.Context, orgID int64, rawDomain string) (*domain.CustomDomain, error) {
	normalized := domain.NormalizeCustomDomain(rawDomain)
	if err := domain.ValidateCustomDomain(normalized, s.rootDomain); err != nil {
		return nil, err
	}

	buf := make([]byte, 12)
	_, _ = rand.Read(buf)
	token := "zerebro-verify=" + hex.EncodeToString(buf)

	return s.storefrontRepo.CreateCustomDomain(ctx, &domain.CustomDomain{
		OrgID:             orgID,
		Domain:            normalized,
		Status:            enums.DomainStatusPendingDNS,
		VerificationToken: token,
	})
}

func (s *StorefrontService) ListCustomDomains(ctx context.Context, orgID int64) ([]domain.CustomDomain, error) {
	return s.storefrontRepo.ListCustomDomains(ctx, orgID)
}

func (s *StorefrontService) VerifyCustomDomain(ctx context.Context, orgID, domainID int64) (*domain.CustomDomain, error) {
	cd, err := s.storefrontRepo.GetCustomDomainByID(ctx, orgID, domainID)
	if err != nil {
		return nil, err
	}

	targetCNAME := "shops." + strings.ToLower(s.rootDomain)
	verified := false

	if cname, err := net.DefaultResolver.LookupCNAME(ctx, cd.Domain); err == nil {
		if strings.TrimSuffix(strings.ToLower(cname), ".") == targetCNAME {
			verified = true
		}
	}
	if !verified {
		if txts, err := net.DefaultResolver.LookupTXT(ctx, "_zerebro."+cd.Domain); err == nil {
			for _, rec := range txts {
				if strings.TrimSpace(rec) == cd.VerificationToken {
					verified = true
					break
				}
			}
		}
	}

	if verified {
		return s.storefrontRepo.UpdateCustomDomainStatus(ctx, orgID, domainID, enums.DomainStatusActive, true)
	}
	return s.storefrontRepo.UpdateCustomDomainStatus(ctx, orgID, domainID, enums.DomainStatusPendingDNS, false)
}

func (s *StorefrontService) DeleteCustomDomain(ctx context.Context, orgID, domainID int64) error {
	return s.storefrontRepo.DeleteCustomDomain(ctx, orgID, domainID)
}
