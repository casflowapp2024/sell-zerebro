package port

import (
	"context"

	"zerebro/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

type OrganizationRepository interface {
	CreateTrx(ctx context.Context, tx pgx.Tx, org *domain.Organization) (*domain.Organization, error)
	AddMemberTrx(ctx context.Context, tx pgx.Tx, member *domain.OrgMember) (*domain.OrgMember, error)
	ListByUserID(ctx context.Context, userID int64) (domain.Organizations, error)
	GetByID(ctx context.Context, orgID int64) (*domain.Organization, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Organization, error)
	GetMemberRole(ctx context.Context, orgID, userID int64) (string, error)
	Update(ctx context.Context, org *domain.Organization) (*domain.Organization, error)
}

type OrganizationService interface {
	Create(ctx context.Context, userID int64, input domain.CreateOrgInput) (*domain.Organization, error)
	ListByUser(ctx context.Context, userID int64) (domain.Organizations, error)
	GetByID(ctx context.Context, orgID int64) (*domain.Organization, error)
	Update(ctx context.Context, orgID int64, patch domain.UpdateOrgPatch) (*domain.Organization, error)
	UploadLogo(ctx context.Context, orgID int64, data []byte) (*domain.UploadedMedia, error)
	ResolveMemberRole(ctx context.Context, orgID, userID int64) (string, error)
}
