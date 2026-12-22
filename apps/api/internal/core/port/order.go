package port

import (
	"context"

	"zerebro/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

type OrderRepository interface {
	UpsertCustomerTrx(ctx context.Context, tx pgx.Tx, c *domain.Customer) (*domain.Customer, error)
	CreateOrderTrx(ctx context.Context, tx pgx.Tx, o *domain.Order) (*domain.Order, error)
	InsertOrderItemsTrx(ctx context.Context, tx pgx.Tx, orgID, orderID int64, items []domain.OrderItem) ([]domain.OrderItem, error)
	ListByOrgID(ctx context.Context, orgID int64, statusFilter string) (domain.Orders, error)
	GetByPublicCode(ctx context.Context, publicCode string) (*domain.Order, error)
	UpdateStatus(ctx context.Context, orgID, orderID int64, status string) (*domain.Order, error)
	UpdatePaymentStatus(ctx context.Context, orgID, orderID int64, paymentStatus string) (*domain.Order, error)
}

type OrderService interface {
	QuotePublic(ctx context.Context, storeSlug string, input domain.CreateOrderInput) (*domain.OrderQuote, error)
	CreatePublic(ctx context.Context, storeSlug string, input domain.CreateOrderInput) (*domain.Order, error)
	UploadPaymentProof(ctx context.Context, storeSlug string, data []byte) (*domain.UploadedMedia, error)
	GetPublicByCode(ctx context.Context, publicCode string) (*domain.Order, error)
	ListByOrg(ctx context.Context, orgID int64, statusFilter string) (domain.Orders, error)
	UpdateStatus(ctx context.Context, orgID, orderID int64, status string) (*domain.Order, error)
	UpdatePaymentStatus(ctx context.Context, orgID, orderID int64, paymentStatus string) (*domain.Order, error)
}
