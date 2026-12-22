package repository

import (
	"context"
	"encoding/json"
	"errors"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type OrderRepository struct {
	db *postgres.DB
}

func NewOrderRepository(db *postgres.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) UpsertCustomerTrx(ctx context.Context, tx pgx.Tx, c *domain.Customer) (*domain.Customer, error) {
	q := `
INSERT INTO customers (org_id, full_name, phone, email)
VALUES ($1, $2, $3, $4)
ON CONFLICT (org_id, phone) DO UPDATE SET
	full_name = EXCLUDED.full_name,
	email = COALESCE(EXCLUDED.email, customers.email),
	updated_at = NOW()
RETURNING id, org_id, full_name, phone, email, notes, created_at, updated_at`

	var out domain.Customer
	err := tx.QueryRow(ctx, q, c.OrgID, c.FullName, c.Phone, c.Email).Scan(
		&out.ID, &out.OrgID, &out.FullName, &out.Phone, &out.Email, &out.Notes, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *OrderRepository) CreateOrderTrx(ctx context.Context, tx pgx.Tx, o *domain.Order) (*domain.Order, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("orders").
		Columns(
			"org_id", "customer_id", "public_code", "source", "fulfillment_type",
			"delivery_zone_id", "delivery_zone_name", "delivery_address", "delivery_details",
			"scheduled_for", "subtotal", "delivery_cost", "payment_fee", "discount", "coupon_code", "total",
			"status", "payment_method", "payment_status", "payment_proof_key", "gateway_reference", "notes",
		).
		Values(
			o.OrgID, o.CustomerID, o.PublicCode, o.Source, o.FulfillmentType,
			o.DeliveryZoneID, o.DeliveryZoneName, o.DeliveryAddress, o.DeliveryDetails,
			o.ScheduledFor, o.Subtotal, o.DeliveryCost, o.PaymentFee, o.Discount, o.CouponCode, o.Total,
			o.Status, o.PaymentMethod, o.PaymentStatus, o.PaymentProofKey, o.GatewayReference, o.Notes,
		).
		Suffix(`RETURNING id, org_id, customer_id, public_code, source, fulfillment_type,
			delivery_zone_id, delivery_zone_name, delivery_address, delivery_details,
			scheduled_for, subtotal, delivery_cost, payment_fee, discount, coupon_code, total,
			status, payment_method, payment_status, payment_proof_key, gateway_reference, notes, created_at, updated_at`).
		ToSql()
	if err != nil {
		return nil, err
	}

	out, err := scanOrderWrite(tx.QueryRow(ctx, query, args...))
	if err != nil {
		return nil, err
	}
	out.CustomerName = o.CustomerName
	out.CustomerPhone = o.CustomerPhone
	out.CustomerEmail = o.CustomerEmail
	return out, nil
}

func (r *OrderRepository) InsertOrderItemsTrx(ctx context.Context, tx pgx.Tx, orgID, orderID int64, items []domain.OrderItem) ([]domain.OrderItem, error) {
	out := make([]domain.OrderItem, 0, len(items))
	for _, it := range items {
		modsB, err := json.Marshal(it.SelectedModifiers)
		if err != nil {
			return nil, err
		}
		var inserted domain.OrderItem
		var modsOut []byte
		err = tx.QueryRow(ctx, `
			INSERT INTO order_items (order_id, org_id, product_id, variant_id, product_name, variant_label, unit_price, quantity, subtotal, selected_modifiers, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			RETURNING id, order_id, org_id, product_id, variant_id, product_name, variant_label, unit_price, quantity, subtotal, selected_modifiers, notes
		`, orderID, orgID, it.ProductID, it.VariantID, it.ProductName, it.VariantLabel, it.UnitPrice, it.Quantity, it.Subtotal, modsB, it.Notes).Scan(
			&inserted.ID, &inserted.OrderID, &inserted.OrgID, &inserted.ProductID, &inserted.VariantID,
			&inserted.ProductName, &inserted.VariantLabel, &inserted.UnitPrice, &inserted.Quantity,
			&inserted.Subtotal, &modsOut, &inserted.Notes,
		)
		if err != nil {
			return nil, err
		}
		_ = json.Unmarshal(modsOut, &inserted.SelectedModifiers)
		if inserted.SelectedModifiers == nil {
			inserted.SelectedModifiers = []domain.SelectedModifier{}
		}
		out = append(out, inserted)
	}
	return out, nil
}

func (r *OrderRepository) ListByOrgID(ctx context.Context, orgID int64, statusFilter string) (domain.Orders, error) {
	qb := r.db.QueryBuilder.
		Select(
			"o.id", "o.org_id", "o.customer_id", "o.public_code", "o.source", "o.fulfillment_type",
			"o.delivery_zone_id", "o.delivery_zone_name", "o.delivery_address", "o.delivery_details",
			"o.scheduled_for", "o.subtotal", "o.delivery_cost", "o.payment_fee", "o.discount", "o.coupon_code", "o.total",
			"o.status", "o.payment_method", "o.payment_status", "o.payment_proof_key", "o.gateway_reference",
			"o.notes", "o.created_at", "o.updated_at",
			"c.full_name", "c.phone", "c.email",
		).
		From("orders o").
		Join("customers c ON c.id = o.customer_id").
		Where(sq.Eq{"o.org_id": orgID}).
		OrderBy("o.created_at DESC").
		Limit(100)

	if statusFilter != "" {
		qb = qb.Where(sq.Eq{"o.status": statusFilter})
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

	orders := make(domain.Orders, 0)
	orderIDs := make([]int64, 0)
	for rows.Next() {
		o, err := scanOrderRead(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, *o)
		orderIDs = append(orderIDs, o.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(orderIDs) == 0 {
		return orders, nil
	}
	return r.hydrateItems(ctx, orders, orderIDs)
}

func (r *OrderRepository) GetByPublicCode(ctx context.Context, publicCode string) (*domain.Order, error) {
	query, args, err := r.db.QueryBuilder.
		Select(
			"o.id", "o.org_id", "o.customer_id", "o.public_code", "o.source", "o.fulfillment_type",
			"o.delivery_zone_id", "o.delivery_zone_name", "o.delivery_address", "o.delivery_details",
			"o.scheduled_for", "o.subtotal", "o.delivery_cost", "o.payment_fee", "o.discount", "o.coupon_code", "o.total",
			"o.status", "o.payment_method", "o.payment_status", "o.payment_proof_key", "o.gateway_reference",
			"o.notes", "o.created_at", "o.updated_at",
			"c.full_name", "c.phone", "c.email",
		).
		From("orders o").
		Join("customers c ON c.id = o.customer_id").
		Where(sq.Eq{"o.public_code": publicCode}).
		ToSql()
	if err != nil {
		return nil, err
	}

	o, err := scanOrderRead(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}

	hydrated, err := r.hydrateItems(ctx, domain.Orders{*o}, []int64{o.ID})
	if err != nil {
		return nil, err
	}
	return &hydrated[0], nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, orgID, orderID int64, status string) (*domain.Order, error) {
	var code string
	err := r.db.QueryRow(ctx, `
		UPDATE orders SET status = $1, updated_at = NOW()
		WHERE id = $2 AND org_id = $3
		RETURNING public_code
	`, status, orderID, orgID).Scan(&code)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	return r.GetByPublicCode(ctx, code)
}

func (r *OrderRepository) UpdatePaymentStatus(ctx context.Context, orgID, orderID int64, paymentStatus string) (*domain.Order, error) {
	var code string
	err := r.db.QueryRow(ctx, `
		UPDATE orders SET payment_status = $1, updated_at = NOW()
		WHERE id = $2 AND org_id = $3
		RETURNING public_code
	`, paymentStatus, orderID, orgID).Scan(&code)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	return r.GetByPublicCode(ctx, code)
}

func (r *OrderRepository) hydrateItems(ctx context.Context, orders domain.Orders, orderIDs []int64) (domain.Orders, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, order_id, org_id, product_id, variant_id, product_name, variant_label,
		       unit_price, quantity, subtotal, selected_modifiers, notes
		FROM order_items
		WHERE order_id = ANY($1)
		ORDER BY id ASC
	`, orderIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byOrder := make(map[int64][]domain.OrderItem)
	for rows.Next() {
		var it domain.OrderItem
		var modsB []byte
		if err := rows.Scan(
			&it.ID, &it.OrderID, &it.OrgID, &it.ProductID, &it.VariantID,
			&it.ProductName, &it.VariantLabel, &it.UnitPrice, &it.Quantity,
			&it.Subtotal, &modsB, &it.Notes,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(modsB, &it.SelectedModifiers)
		if it.SelectedModifiers == nil {
			it.SelectedModifiers = []domain.SelectedModifier{}
		}
		byOrder[it.OrderID] = append(byOrder[it.OrderID], it)
	}

	for i := range orders {
		orders[i].Items = byOrder[orders[i].ID]
		if orders[i].Items == nil {
			orders[i].Items = []domain.OrderItem{}
		}
	}
	return orders, nil
}

func scanOrderWrite(row pgx.Row) (*domain.Order, error) {
	var o domain.Order
	err := row.Scan(
		&o.ID, &o.OrgID, &o.CustomerID, &o.PublicCode, &o.Source, &o.FulfillmentType,
		&o.DeliveryZoneID, &o.DeliveryZoneName, &o.DeliveryAddress, &o.DeliveryDetails,
		&o.ScheduledFor, &o.Subtotal, &o.DeliveryCost, &o.PaymentFee, &o.Discount, &o.CouponCode, &o.Total,
		&o.Status, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentProofKey, &o.GatewayReference,
		&o.Notes, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func scanOrderRead(row pgx.Row) (*domain.Order, error) {
	var o domain.Order
	err := row.Scan(
		&o.ID, &o.OrgID, &o.CustomerID, &o.PublicCode, &o.Source, &o.FulfillmentType,
		&o.DeliveryZoneID, &o.DeliveryZoneName, &o.DeliveryAddress, &o.DeliveryDetails,
		&o.ScheduledFor, &o.Subtotal, &o.DeliveryCost, &o.PaymentFee, &o.Discount, &o.CouponCode, &o.Total,
		&o.Status, &o.PaymentMethod, &o.PaymentStatus, &o.PaymentProofKey, &o.GatewayReference,
		&o.Notes, &o.CreatedAt, &o.UpdatedAt,
		&o.CustomerName, &o.CustomerPhone, &o.CustomerEmail,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}
