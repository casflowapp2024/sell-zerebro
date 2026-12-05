package service

import (
	"context"
	"strings"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/jackc/pgx/v5"
)

type OrderService struct {
	orderRepo      port.OrderRepository
	orgRepo        port.OrganizationRepository
	storefrontRepo port.StorefrontRepository
	catalogRepo    port.CatalogRepository
	zoneRepo       port.DeliveryZoneRepository
	txManager      port.TransactionManager
}

func NewOrderService(
	orderRepo port.OrderRepository,
	orgRepo port.OrganizationRepository,
	storefrontRepo port.StorefrontRepository,
	catalogRepo port.CatalogRepository,
	zoneRepo port.DeliveryZoneRepository,
	txManager port.TransactionManager,
) *OrderService {
	return &OrderService{
		orderRepo:      orderRepo,
		orgRepo:        orgRepo,
		storefrontRepo: storefrontRepo,
		catalogRepo:    catalogRepo,
		zoneRepo:       zoneRepo,
		txManager:      txManager,
	}
}

func (s *OrderService) QuotePublic(ctx context.Context, storeSlug string, input domain.CreateOrderInput) (*domain.OrderQuote, error) {
	input.Normalize()
	org, sf, products, zone, err := s.loadPricingContext(ctx, storeSlug, input.DeliveryZoneID)
	if err != nil {
		return nil, err
	}
	return domain.BuildOrderQuote(input, products, zone, *sf, org.Timezone, time.Now().UTC())
}

func (s *OrderService) CreatePublic(ctx context.Context, storeSlug string, input domain.CreateOrderInput) (*domain.Order, error) {
	input.Normalize()
	org, sf, products, zone, err := s.loadPricingContext(ctx, storeSlug, input.DeliveryZoneID)
	if err != nil {
		return nil, err
	}

	quote, err := domain.BuildOrderQuote(input, products, zone, *sf, org.Timezone, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if err := domain.ValidateOrderForCreation(input, quote, zone, *sf); err != nil {
		return nil, err
	}

	var zoneName *string
	if zone != nil {
		n := zone.Name
		zoneName = &n
	}

	var created *domain.Order
	err = s.txManager.WithTransaction(ctx, func(ctx context.Context, tx pgx.Tx) error {
		cust, err := s.orderRepo.UpsertCustomerTrx(ctx, tx, &domain.Customer{
			OrgID:    org.ID,
			FullName: input.CustomerName,
			Phone:    input.CustomerPhone,
			Email:    input.CustomerEmail,
		})
		if err != nil {
			return err
		}

		order := &domain.Order{
			OrgID:            org.ID,
			CustomerID:       cust.ID,
			PublicCode:       domain.GenerateOrderCode(),
			Source:           input.Source,
			FulfillmentType:  input.FulfillmentType,
			DeliveryZoneID:   input.DeliveryZoneID,
			DeliveryZoneName: zoneName,
			DeliveryAddress:  input.DeliveryAddress,
			DeliveryDetails:  input.DeliveryDetails,
			ScheduledFor:     input.ScheduledFor,
			Subtotal:         quote.Subtotal,
			DeliveryCost:     quote.DeliveryCost,
			PaymentFee:       quote.PaymentFee,
			Total:            quote.Total,
			Status:           enums.OrderStatusPending,
			PaymentMethod:    input.PaymentMethod,
			PaymentStatus:    domain.InitialPaymentStatus(input.PaymentMethod, input.PaymentProofKey),
			PaymentProofKey:  input.PaymentProofKey,
			Notes:            input.Notes,
			CustomerName:     cust.FullName,
			CustomerPhone:    cust.Phone,
			CustomerEmail:    cust.Email,
		}

		created, err = s.orderRepo.CreateOrderTrx(ctx, tx, order)
		if err != nil {
			return err
		}

		created.Items, err = s.orderRepo.InsertOrderItemsTrx(ctx, tx, org.ID, created.ID, quote.Items)
		return err
	})
	return created, err
}

func (s *OrderService) GetPublicByCode(ctx context.Context, publicCode string) (*domain.Order, error) {
	return s.orderRepo.GetByPublicCode(ctx, strings.ToUpper(strings.TrimSpace(publicCode)))
}

func (s *OrderService) ListByOrg(ctx context.Context, orgID int64, statusFilter string) (domain.Orders, error) {
	return s.orderRepo.ListByOrgID(ctx, orgID, statusFilter)
}

func (s *OrderService) UpdateStatus(ctx context.Context, orgID, orderID int64, status string) (*domain.Order, error) {
	if err := domain.ValidateOrderStatus(status); err != nil {
		return nil, err
	}
	return s.orderRepo.UpdateStatus(ctx, orgID, orderID, status)
}

func (s *OrderService) UpdatePaymentStatus(ctx context.Context, orgID, orderID int64, paymentStatus string) (*domain.Order, error) {
	if err := domain.ValidatePaymentStatus(paymentStatus); err != nil {
		return nil, err
	}
	return s.orderRepo.UpdatePaymentStatus(ctx, orgID, orderID, paymentStatus)
}

func (s *OrderService) loadPricingContext(
	ctx context.Context,
	storeSlug string,
	zoneID *int64,
) (*domain.Organization, *domain.StorefrontConfig, domain.Products, *domain.DeliveryZone, error) {
	org, err := s.orgRepo.GetBySlug(ctx, domain.NormalizeSlug(storeSlug))
	if err != nil {
		return nil, nil, nil, nil, err
	}
	sf, err := s.storefrontRepo.GetByOrgID(ctx, org.ID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	products, err := s.catalogRepo.ListProducts(ctx, org.ID, domain.ProductFilters{ActiveOnly: true})
	if err != nil {
		return nil, nil, nil, nil, err
	}

	var matchedZone *domain.DeliveryZone
	if zoneID != nil {
		zones, err := s.zoneRepo.ListByOrgID(ctx, org.ID, true)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		for i := range zones {
			if zones[i].ID == *zoneID {
				matchedZone = &zones[i]
				break
			}
		}
	}
	return org, sf, products, matchedZone, nil
}
