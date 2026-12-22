package repository

import (
	"context"
	"encoding/json"
	"errors"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type StorefrontRepository struct {
	db *postgres.DB
}

func NewStorefrontRepository(db *postgres.DB) *StorefrontRepository {
	return &StorefrontRepository{db: db}
}

func (r *StorefrontRepository) UpsertTrx(ctx context.Context, tx pgx.Tx, cfg *domain.StorefrontConfig) (*domain.StorefrontConfig, error) {
	return r.upsertExec(ctx, tx.QueryRow, cfg)
}

func (r *StorefrontRepository) Upsert(ctx context.Context, cfg *domain.StorefrontConfig) (*domain.StorefrontConfig, error) {
	return r.upsertExec(ctx, r.db.QueryRow, cfg)
}

func (r *StorefrontRepository) upsertExec(
	ctx context.Context,
	queryRow func(context.Context, string, ...any) pgx.Row,
	cfg *domain.StorefrontConfig,
) (*domain.StorefrontConfig, error) {
	colorsB, err := json.Marshal(cfg.Colors)
	if err != nil {
		return nil, err
	}
	typoB, err := json.Marshal(cfg.Typography)
	if err != nil {
		return nil, err
	}
	heroB, err := json.Marshal(cfg.Hero)
	if err != nil {
		return nil, err
	}
	hoursB, err := json.Marshal(cfg.BusinessHours)
	if err != nil {
		return nil, err
	}
	fulfillB, err := json.Marshal(cfg.FulfillmentModes)
	if err != nil {
		return nil, err
	}
	payB, err := json.Marshal(cfg.PaymentMethods)
	if err != nil {
		return nil, err
	}
	socialB, err := json.Marshal(cfg.SocialLinks)
	if err != nil {
		return nil, err
	}
	layoutB, err := json.Marshal(cfg.Layout)
	if err != nil {
		return nil, err
	}

	q := `
INSERT INTO storefront_configs (
	org_id, theme_preset, colors, typography, hero, business_hours,
	fulfillment_modes, payment_methods, social_links, layout, is_published, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
ON CONFLICT (org_id) DO UPDATE SET
	theme_preset = EXCLUDED.theme_preset,
	colors = EXCLUDED.colors,
	typography = EXCLUDED.typography,
	hero = EXCLUDED.hero,
	business_hours = EXCLUDED.business_hours,
	fulfillment_modes = EXCLUDED.fulfillment_modes,
	payment_methods = EXCLUDED.payment_methods,
	social_links = EXCLUDED.social_links,
	layout = EXCLUDED.layout,
	is_published = EXCLUDED.is_published,
	updated_at = NOW()
RETURNING org_id, theme_preset, colors, typography, hero, business_hours,
	fulfillment_modes, payment_methods, social_links, layout, is_published, updated_at`

	return scanStorefront(queryRow(ctx, q,
		cfg.OrgID, cfg.ThemePreset, colorsB, typoB, heroB, hoursB,
		fulfillB, payB, socialB, layoutB, cfg.IsPublished,
	))
}

func (r *StorefrontRepository) GetByOrgID(ctx context.Context, orgID int64) (*domain.StorefrontConfig, error) {
	query, args, err := r.db.QueryBuilder.
		Select("org_id", "theme_preset", "colors", "typography", "hero", "business_hours", "fulfillment_modes", "payment_methods", "social_links", "layout", "is_published", "updated_at").
		From("storefront_configs").
		Where(sq.Eq{"org_id": orgID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	out, err := scanStorefront(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrStorefrontNotFound
	}
	return out, err
}

func (r *StorefrontRepository) ResolveSlugByCustomDomain(ctx context.Context, customDomain string) (string, error) {
	query, args, err := r.db.QueryBuilder.
		Select("o.slug").
		From("custom_domains cd").
		Join("organizations o ON o.id = cd.org_id").
		Where(sq.Eq{
			"cd.domain":  customDomain,
			"cd.status":  enums.DomainStatusActive,
			"o.is_active": true,
		}).
		ToSql()
	if err != nil {
		return "", err
	}

	var slug string
	err = r.db.QueryRow(ctx, query, args...).Scan(&slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrCustomDomainNotFound
	}
	return slug, err
}

func (r *StorefrontRepository) CreateCustomDomain(ctx context.Context, cd *domain.CustomDomain) (*domain.CustomDomain, error) {
	var out domain.CustomDomain
	err := r.db.QueryRow(ctx, `
		INSERT INTO custom_domains (org_id, domain, status, verification_token)
		VALUES ($1, $2, $3, $4)
		RETURNING id, org_id, domain, status, verification_token, verified_at, created_at, updated_at
	`, cd.OrgID, cd.Domain, cd.Status, cd.VerificationToken).Scan(
		&out.ID, &out.OrgID, &out.Domain, &out.Status, &out.VerificationToken, &out.VerifiedAt, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		if r.db.ErrorCode(err) == enums.PgErrUniqueViolation {
			return nil, domain.ErrConflict
		}
		return nil, err
	}
	return &out, nil
}

func (r *StorefrontRepository) ListCustomDomains(ctx context.Context, orgID int64) ([]domain.CustomDomain, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, org_id, domain, status, verification_token, verified_at, created_at, updated_at
		FROM custom_domains WHERE org_id = $1 ORDER BY created_at DESC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.CustomDomain, 0)
	for rows.Next() {
		var cd domain.CustomDomain
		if err := rows.Scan(&cd.ID, &cd.OrgID, &cd.Domain, &cd.Status, &cd.VerificationToken, &cd.VerifiedAt, &cd.CreatedAt, &cd.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, cd)
	}
	return out, rows.Err()
}

func (r *StorefrontRepository) GetCustomDomainByID(ctx context.Context, orgID, domainID int64) (*domain.CustomDomain, error) {
	var cd domain.CustomDomain
	err := r.db.QueryRow(ctx, `
		SELECT id, org_id, domain, status, verification_token, verified_at, created_at, updated_at
		FROM custom_domains WHERE id = $1 AND org_id = $2
	`, domainID, orgID).Scan(
		&cd.ID, &cd.OrgID, &cd.Domain, &cd.Status, &cd.VerificationToken, &cd.VerifiedAt, &cd.CreatedAt, &cd.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCustomDomainNotFound
	}
	return &cd, err
}

func (r *StorefrontRepository) UpdateCustomDomainStatus(ctx context.Context, orgID, domainID int64, status string, verified bool) (*domain.CustomDomain, error) {
	var cd domain.CustomDomain
	err := r.db.QueryRow(ctx, `
		UPDATE custom_domains
		SET status = $1,
		    verified_at = CASE WHEN $2 THEN NOW() ELSE verified_at END,
		    updated_at = NOW()
		WHERE id = $3 AND org_id = $4
		RETURNING id, org_id, domain, status, verification_token, verified_at, created_at, updated_at
	`, status, verified, domainID, orgID).Scan(
		&cd.ID, &cd.OrgID, &cd.Domain, &cd.Status, &cd.VerificationToken, &cd.VerifiedAt, &cd.CreatedAt, &cd.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCustomDomainNotFound
	}
	return &cd, err
}

func (r *StorefrontRepository) DeleteCustomDomain(ctx context.Context, orgID, domainID int64) error {
	tag, err := r.db.Exec(ctx, "DELETE FROM custom_domains WHERE id = $1 AND org_id = $2", domainID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrCustomDomainNotFound
	}
	return nil
}

func scanStorefront(row pgx.Row) (*domain.StorefrontConfig, error) {
	var cfg domain.StorefrontConfig
	var colorsB, typoB, heroB, hoursB, fulfillB, payB, socialB, layoutB []byte

	if err := row.Scan(
		&cfg.OrgID, &cfg.ThemePreset, &colorsB, &typoB, &heroB, &hoursB,
		&fulfillB, &payB, &socialB, &layoutB, &cfg.IsPublished, &cfg.UpdatedAt,
	); err != nil {
		return nil, err
	}

	_ = json.Unmarshal(colorsB, &cfg.Colors)
	_ = json.Unmarshal(typoB, &cfg.Typography)
	_ = json.Unmarshal(heroB, &cfg.Hero)
	_ = json.Unmarshal(hoursB, &cfg.BusinessHours)
	_ = json.Unmarshal(fulfillB, &cfg.FulfillmentModes)
	_ = json.Unmarshal(payB, &cfg.PaymentMethods)
	_ = json.Unmarshal(socialB, &cfg.SocialLinks)
	_ = json.Unmarshal(layoutB, &cfg.Layout)

	return &cfg, nil
}
