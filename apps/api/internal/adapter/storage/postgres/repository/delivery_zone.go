package repository

import (
	"context"
	"errors"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type DeliveryZoneRepository struct {
	db *postgres.DB
}

func NewDeliveryZoneRepository(db *postgres.DB) *DeliveryZoneRepository {
	return &DeliveryZoneRepository{db: db}
}

func (r *DeliveryZoneRepository) CreateTrx(ctx context.Context, tx pgx.Tx, z *domain.DeliveryZone) (*domain.DeliveryZone, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("delivery_zones").
		Columns("org_id", "name", "cost", "min_order_amount", "free_shipping_threshold", "estimated_minutes", "is_active", "position").
		Values(z.OrgID, z.Name, z.Cost, z.MinOrderAmount, z.FreeShippingThreshold, z.EstimatedMinutes, z.IsActive, z.Position).
		Suffix("RETURNING id, org_id, name, cost, min_order_amount, free_shipping_threshold, estimated_minutes, is_active, position, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, err
	}
	return scanDeliveryZone(tx.QueryRow(ctx, query, args...))
}

func (r *DeliveryZoneRepository) UpdateTrx(ctx context.Context, tx pgx.Tx, z *domain.DeliveryZone) (*domain.DeliveryZone, error) {
	query, args, err := r.db.QueryBuilder.
		Update("delivery_zones").
		Set("name", z.Name).
		Set("cost", z.Cost).
		Set("min_order_amount", z.MinOrderAmount).
		Set("free_shipping_threshold", z.FreeShippingThreshold).
		Set("estimated_minutes", z.EstimatedMinutes).
		Set("is_active", z.IsActive).
		Set("position", z.Position).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": z.ID, "org_id": z.OrgID}).
		Suffix("RETURNING id, org_id, name, cost, min_order_amount, free_shipping_threshold, estimated_minutes, is_active, position, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, err
	}
	out, err := scanDeliveryZone(tx.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrDeliveryZoneNotFound
	}
	return out, err
}

func (r *DeliveryZoneRepository) ReplaceAliasesTrx(ctx context.Context, tx pgx.Tx, orgID, zoneID int64, aliases []string) error {
	if _, err := tx.Exec(ctx, "DELETE FROM delivery_zone_aliases WHERE zone_id = $1 AND org_id = $2", zoneID, orgID); err != nil {
		return err
	}
	for _, alias := range aliases {
		if _, err := tx.Exec(ctx, "INSERT INTO delivery_zone_aliases (zone_id, org_id, alias) VALUES ($1, $2, $3)", zoneID, orgID, alias); err != nil {
			return err
		}
	}
	return nil
}

func (r *DeliveryZoneRepository) ListByOrgID(ctx context.Context, orgID int64, activeOnly bool) (domain.DeliveryZones, error) {
	qb := r.db.QueryBuilder.
		Select("id", "org_id", "name", "cost", "min_order_amount", "free_shipping_threshold", "estimated_minutes", "is_active", "position", "created_at", "updated_at").
		From("delivery_zones").
		Where(sq.Eq{"org_id": orgID}).
		OrderBy("position ASC", "name ASC")

	if activeOnly {
		qb = qb.Where(sq.Eq{"is_active": true})
	}

	query, args, err := qb.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	zones := make(domain.DeliveryZones, 0)
	zoneIDs := make([]int64, 0)
	for rows.Next() {
		z, err := scanDeliveryZone(rows)
		if err != nil {
			return nil, err
		}
		z.Aliases = []string{}
		zones = append(zones, *z)
		zoneIDs = append(zoneIDs, z.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(zoneIDs) == 0 {
		return zones, nil
	}

	aRows, err := r.db.Query(ctx, "SELECT zone_id, alias FROM delivery_zone_aliases WHERE zone_id = ANY($1) ORDER BY id ASC", zoneIDs)
	if err != nil {
		return nil, err
	}
	defer aRows.Close()

	aliasMap := make(map[int64][]string)
	for aRows.Next() {
		var zid int64
		var alias string
		if err := aRows.Scan(&zid, &alias); err != nil {
			return nil, err
		}
		aliasMap[zid] = append(aliasMap[zid], alias)
	}

	for i := range zones {
		if list, ok := aliasMap[zones[i].ID]; ok {
			zones[i].Aliases = list
		}
	}
	return zones, nil
}

func (r *DeliveryZoneRepository) Delete(ctx context.Context, orgID, zoneID int64) error {
	tag, err := r.db.Exec(ctx, "DELETE FROM delivery_zones WHERE id = $1 AND org_id = $2", zoneID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrDeliveryZoneNotFound
	}
	return nil
}

func scanDeliveryZone(row pgx.Row) (*domain.DeliveryZone, error) {
	var z domain.DeliveryZone
	if err := row.Scan(
		&z.ID, &z.OrgID, &z.Name, &z.Cost, &z.MinOrderAmount, &z.FreeShippingThreshold,
		&z.EstimatedMinutes, &z.IsActive, &z.Position, &z.CreatedAt, &z.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &z, nil
}
