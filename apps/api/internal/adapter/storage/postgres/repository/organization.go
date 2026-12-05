package repository

import (
	"context"
	"errors"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type OrganizationRepository struct {
	db *postgres.DB
}

func NewOrganizationRepository(db *postgres.DB) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

func (r *OrganizationRepository) CreateTrx(ctx context.Context, tx pgx.Tx, o *domain.Organization) (*domain.Organization, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("organizations").
		Columns("slug", "name", "business_category", "description", "logo_key", "currency", "timezone", "is_active", "created_by").
		Values(o.Slug, o.Name, o.BusinessCategory, o.Description, o.LogoKey, o.Currency, o.Timezone, o.IsActive, o.CreatedBy).
		Suffix("RETURNING id, slug, name, business_category, description, logo_key, currency, timezone, is_active, created_by, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, err
	}

	out, err := scanOrg(tx.QueryRow(ctx, query, args...))
	if err != nil {
		if r.db.ErrorCode(err) == enums.PgErrUniqueViolation {
			return nil, domain.ErrOrgSlugTaken
		}
		return nil, err
	}
	return out, nil
}

func (r *OrganizationRepository) AddMemberTrx(ctx context.Context, tx pgx.Tx, m *domain.OrgMember) (*domain.OrgMember, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("org_members").
		Columns("org_id", "user_id", "role").
		Values(m.OrgID, m.UserID, m.Role).
		Suffix("RETURNING id, org_id, user_id, role, created_at").
		ToSql()
	if err != nil {
		return nil, err
	}

	var out domain.OrgMember
	err = tx.QueryRow(ctx, query, args...).Scan(&out.ID, &out.OrgID, &out.UserID, &out.Role, &out.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *OrganizationRepository) ListByUserID(ctx context.Context, userID int64) (domain.Organizations, error) {
	query, args, err := r.db.QueryBuilder.
		Select("o.id", "o.slug", "o.name", "o.business_category", "o.description", "o.logo_key", "o.currency", "o.timezone", "o.is_active", "o.created_by", "o.created_at", "o.updated_at", "m.role").
		From("organizations o").
		Join("org_members m ON m.org_id = o.id").
		Where(sq.Eq{"m.user_id": userID}).
		OrderBy("o.created_at DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orgs := make(domain.Organizations, 0)
	for rows.Next() {
		var o domain.Organization
		if err := rows.Scan(
			&o.ID, &o.Slug, &o.Name, &o.BusinessCategory, &o.Description, &o.LogoKey,
			&o.Currency, &o.Timezone, &o.IsActive, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt, &o.Role,
		); err != nil {
			return nil, err
		}
		orgs = append(orgs, o)
	}
	return orgs, rows.Err()
}

func (r *OrganizationRepository) GetByID(ctx context.Context, orgID int64) (*domain.Organization, error) {
	query, args, err := r.db.QueryBuilder.
		Select("id", "slug", "name", "business_category", "description", "logo_key", "currency", "timezone", "is_active", "created_by", "created_at", "updated_at").
		From("organizations").
		Where(sq.Eq{"id": orgID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	out, err := scanOrg(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrOrgNotFound
	}
	return out, err
}

func (r *OrganizationRepository) GetBySlug(ctx context.Context, slug string) (*domain.Organization, error) {
	query, args, err := r.db.QueryBuilder.
		Select("id", "slug", "name", "business_category", "description", "logo_key", "currency", "timezone", "is_active", "created_by", "created_at", "updated_at").
		From("organizations").
		Where(sq.Eq{"slug": slug, "is_active": true}).
		ToSql()
	if err != nil {
		return nil, err
	}

	out, err := scanOrg(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrOrgNotFound
	}
	return out, err
}

func (r *OrganizationRepository) GetMemberRole(ctx context.Context, orgID, userID int64) (string, error) {
	query, args, err := r.db.QueryBuilder.
		Select("role").
		From("org_members").
		Where(sq.Eq{"org_id": orgID, "user_id": userID}).
		ToSql()
	if err != nil {
		return "", err
	}

	var role string
	err = r.db.QueryRow(ctx, query, args...).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotOrgMember
	}
	return role, err
}

func (r *OrganizationRepository) Update(ctx context.Context, o *domain.Organization) (*domain.Organization, error) {
	query, args, err := r.db.QueryBuilder.
		Update("organizations").
		Set("name", o.Name).
		Set("business_category", o.BusinessCategory).
		Set("description", o.Description).
		Set("logo_key", o.LogoKey).
		Set("currency", o.Currency).
		Set("timezone", o.Timezone).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": o.ID}).
		Suffix("RETURNING id, slug, name, business_category, description, logo_key, currency, timezone, is_active, created_by, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, err
	}
	return scanOrg(r.db.QueryRow(ctx, query, args...))
}

func scanOrg(row pgx.Row) (*domain.Organization, error) {
	var o domain.Organization
	err := row.Scan(
		&o.ID, &o.Slug, &o.Name, &o.BusinessCategory, &o.Description, &o.LogoKey,
		&o.Currency, &o.Timezone, &o.IsActive, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}
