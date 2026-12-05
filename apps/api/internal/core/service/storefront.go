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
	rootDomain     string
}

func NewStorefrontService(
	storefrontRepo port.StorefrontRepository,
	orgRepo port.OrganizationRepository,
	rootDomain string,
) *StorefrontService {
	return &StorefrontService{
		storefrontRepo: storefrontRepo,
		orgRepo:        orgRepo,
		rootDomain:     rootDomain,
	}
}

func (s *StorefrontService) GetByOrgID(ctx context.Context, orgID int64) (*domain.StorefrontConfig, error) {
	return s.storefrontRepo.GetByOrgID(ctx, orgID)
}

func (s *StorefrontService) Update(ctx context.Context, orgID int64, cfg domain.StorefrontConfig) (*domain.StorefrontConfig, error) {
	cfg.OrgID = orgID
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return s.storefrontRepo.Upsert(ctx, &cfg)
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

	return &domain.PublicStorefront{
		Organization: *org,
		Config:       *cfg,
		IsOpenNow:    cfg.IsOpenAt(time.Now().UTC(), org.Timezone),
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
