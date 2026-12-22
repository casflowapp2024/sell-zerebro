package repository

import (
	"context"
	"errors"
	"strings"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type CouponRepository struct {
	db *postgres.DB
}

func NewCouponRepository(db *postgres.DB) *CouponRepository {
	return &CouponRepository{db: db}
}

var couponColumns = []string{
	"id", "org_id", "code", "description", "discount_type", "discount_value",
	"max_discount_amount", "min_order_amount", "starts_at", "ends_at",
	"usage_limit", "used_count", "per_customer_limit", "is_active",
	"created_at", "updated_at",
}

func (r *CouponRepository) Create(ctx context.Context, c *domain.Coupon) (*domain.Coupon, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("coupons").
		Columns(
			"org_id", "code", "description", "discount_type", "discount_value",
			"max_discount_amount", "min_order_amount", "starts_at", "ends_at",
			"usage_limit", "per_customer_limit", "is_active",
		).
		Values(
			c.OrgID, c.Code, c.Description, c.DiscountType, c.DiscountValue,
			c.MaxDiscountAmount, c.MinOrderAmount, c.StartsAt, c.EndsAt,
			c.UsageLimit, c.PerCustomerLimit, c.IsActive,
		).
		Suffix("RETURNING " + joinColumns(couponColumns)).
		ToSql()
	if err != nil {
		return nil, err
	}
	out, err := scanCoupon(r.db.QueryRow(ctx, query, args...))
	if r.db.ErrorCode(err) == enums.PgErrUniqueViolation {
		return nil, domain.ErrInvalidCoupon
	}
	return out, err
}

func (r *CouponRepository) Update(ctx context.Context, c *domain.Coupon) (*domain.Coupon, error) {
	query, args, err := r.db.QueryBuilder.
		Update("coupons").
		Set("code", c.Code).
		Set("description", c.Description).
		Set("discount_type", c.DiscountType).
		Set("discount_value", c.DiscountValue).
		Set("max_discount_amount", c.MaxDiscountAmount).
		Set("min_order_amount", c.MinOrderAmount).
		Set("starts_at", c.StartsAt).
		Set("ends_at", c.EndsAt).
		Set("usage_limit", c.UsageLimit).
		Set("per_customer_limit", c.PerCustomerLimit).
		Set("is_active", c.IsActive).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": c.ID, "org_id": c.OrgID}).
		Suffix("RETURNING " + joinColumns(couponColumns)).
		ToSql()
	if err != nil {
		return nil, err
	}
	out, err := scanCoupon(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCouponNotFound
	}
	if r.db.ErrorCode(err) == enums.PgErrUniqueViolation {
		return nil, domain.ErrInvalidCoupon
	}
	return out, err
}

func (r *CouponRepository) Delete(ctx context.Context, orgID, couponID int64) error {
	tag, err := r.db.Exec(ctx, "DELETE FROM coupons WHERE id = $1 AND org_id = $2", couponID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrCouponNotFound
	}
	return nil
}

func (r *CouponRepository) ListByOrgID(ctx context.Context, orgID int64) (domain.Coupons, error) {
	query, args, err := r.db.QueryBuilder.
		Select(couponColumns...).
		From("coupons").
		Where(sq.Eq{"org_id": orgID}).
		OrderBy("created_at DESC").
		ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(domain.Coupons, 0)
	for rows.Next() {
		c, err := scanCoupon(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *CouponRepository) GetByCode(ctx context.Context, orgID int64, code string) (*domain.Coupon, error) {
	query, args, err := r.db.QueryBuilder.
		Select(couponColumns...).
		From("coupons").
		Where(sq.Eq{"org_id": orgID, "code": code}).
		ToSql()
	if err != nil {
		return nil, err
	}
	out, err := scanCoupon(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCouponNotFound
	}
	return out, err
}

func (r *CouponRepository) CountCustomerRedemptions(ctx context.Context, orgID, couponID int64, customerPhone string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		  FROM coupon_redemptions cr
		  JOIN customers c ON c.id = cr.customer_id
		 WHERE cr.org_id = $1 AND cr.coupon_id = $2 AND c.phone = $3
	`, orgID, couponID, customerPhone).Scan(&count)
	return count, err
}

// IncrementUsageTrx atomically claims one use of the coupon: the WHERE clause
// re-checks usage_limit inside the same UPDATE, so two concurrent orders racing for
// the last use of a limited coupon cannot both succeed.
func (r *CouponRepository) IncrementUsageTrx(ctx context.Context, tx pgx.Tx, couponID int64) (bool, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE coupons
		   SET used_count = used_count + 1, updated_at = NOW()
		 WHERE id = $1
		   AND (usage_limit IS NULL OR used_count < usage_limit)
	`, couponID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *CouponRepository) InsertRedemptionTrx(ctx context.Context, tx pgx.Tx, red *domain.CouponRedemption) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO coupon_redemptions (org_id, coupon_id, order_id, customer_id, amount)
		VALUES ($1, $2, $3, $4, $5)
	`, red.OrgID, red.CouponID, red.OrderID, red.CustomerID, red.Amount)
	return err
}

func scanCoupon(row pgx.Row) (*domain.Coupon, error) {
	var c domain.Coupon
	if err := row.Scan(
		&c.ID, &c.OrgID, &c.Code, &c.Description, &c.DiscountType, &c.DiscountValue,
		&c.MaxDiscountAmount, &c.MinOrderAmount, &c.StartsAt, &c.EndsAt,
		&c.UsageLimit, &c.UsedCount, &c.PerCustomerLimit, &c.IsActive,
		&c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &c, nil
}

func joinColumns(cols []string) string {
	return strings.Join(cols, ", ")
}
