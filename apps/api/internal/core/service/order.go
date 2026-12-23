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
	couponRepo     port.CouponRepository
	storage        port.ObjectStorage
	txManager      port.TransactionManager
}

func NewOrderService(
	orderRepo port.OrderRepository,
	orgRepo port.OrganizationRepository,
	storefrontRepo port.StorefrontRepository,
	catalogRepo port.CatalogRepository,
	zoneRepo port.DeliveryZoneRepository,
	couponRepo port.CouponRepository,
	storage port.ObjectStorage,
	txManager port.TransactionManager,
) *OrderService {
	return &OrderService{
		orderRepo:      orderRepo,
		orgRepo:        orgRepo,
		storefrontRepo: storefrontRepo,
		catalogRepo:    catalogRepo,
		zoneRepo:       zoneRepo,
		couponRepo:     couponRepo,
		storage:        storage,
		txManager:      txManager,
	}
}

func (s *OrderService) QuotePublic(ctx context.Context, storeSlug string, input domain.CreateOrderInput) (*domain.OrderQuote, error) {
	input.Normalize()
	org, sf, products, zone, err := s.loadPricingContext(ctx, storeSlug, input.DeliveryZoneID)
	if err != nil {
		return nil, err
	}
	coupon, uses, err := s.resolveCoupon(ctx, org.ID, input.CouponCode, input.CustomerPhone)
	if err != nil {
		return nil, err
	}
	return domain.BuildOrderQuote(input, products, zone, *sf, org.Timezone, time.Now().UTC(), coupon, uses)
}

func (s *OrderService) CreatePublic(ctx context.Context, storeSlug string, input domain.CreateOrderInput) (*domain.Order, error) {
	input.Normalize()
	org, sf, products, zone, err := s.loadPricingContext(ctx, storeSlug, input.DeliveryZoneID)
	if err != nil {
		return nil, err
	}
	coupon, uses, err := s.resolveCoupon(ctx, org.ID, input.CouponCode, input.CustomerPhone)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	quote, err := domain.BuildOrderQuote(input, products, zone, *sf, org.Timezone, now, coupon, uses)
	if err != nil {
		return nil, err
	}
	if err := domain.ValidateOrderForCreation(input, quote, zone, *sf, now, org.Timezone); err != nil {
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
			Discount:         quote.Discount,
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
		if quote.AppliedCoupon != nil {
			code := quote.AppliedCoupon.Code
			order.CouponCode = &code
		}

		created, err = s.orderRepo.CreateOrderTrx(ctx, tx, order)
		if err != nil {
			return err
		}

		created.Items, err = s.orderRepo.InsertOrderItemsTrx(ctx, tx, org.ID, created.ID, quote.Items)
		if err != nil {
			return err
		}

		// The quote priced in this coupon's discount, so the customer agreed to a
		// total that assumes it applies. Claim it atomically inside this same
		// transaction: if another order raced us for the last use of a limited
		// coupon and won, abort — the whole order rolls back rather than charging
		// the customer a total that no longer matches reality.
		if coupon != nil && quote.AppliedCoupon != nil {
			ok, err := s.couponRepo.IncrementUsageTrx(ctx, tx, coupon.ID)
			if err != nil {
				return err
			}
			if !ok {
				return domain.ErrCouponExhausted
			}
			if err := s.couponRepo.InsertRedemptionTrx(ctx, tx, &domain.CouponRedemption{
				OrgID:      org.ID,
				CouponID:   coupon.ID,
				OrderID:    created.ID,
				CustomerID: &cust.ID,
				Amount:     quote.AppliedCoupon.Amount,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	return created, err
}

// resolveCoupon looks up an optional coupon code and how many times this customer
// has already redeemed it. Returns (nil, 0, nil) when code is nil — "no coupon" is
// not an error. An unknown code is: the customer typed something wrong and needs to
// know, not a reason to silently proceed without a coupon.
func (s *OrderService) resolveCoupon(ctx context.Context, orgID int64, code *string, customerPhone string) (*domain.Coupon, int, error) {
	if code == nil {
		return nil, 0, nil
	}
	coupon, err := s.couponRepo.GetByCode(ctx, orgID, *code)
	if err != nil {
		return nil, 0, err
	}
	uses, err := s.couponRepo.CountCustomerRedemptions(ctx, orgID, coupon.ID, customerPhone)
	if err != nil {
		return nil, 0, err
	}
	return coupon, uses, nil
}

func (s *OrderService) GetPublicByCode(ctx context.Context, publicCode string) (*domain.Order, error) {
	return s.orderRepo.GetByPublicCode(ctx, strings.ToUpper(strings.TrimSpace(publicCode)))
}

func (s *OrderService) ListByOrg(ctx context.Context, orgID int64, statusFilter string) (domain.Orders, error) {
	orders, err := s.orderRepo.ListByOrgID(ctx, orgID, statusFilter)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		s.resolvePaymentProofURL(&orders[i])
	}
	return orders, nil
}

// UploadPaymentProof lets an anonymous buyer attach proof of a bank transfer before
// confirming their order. The slug only resolves which org's storage prefix the image
// belongs under; the caller never needs an account.
func (s *OrderService) UploadPaymentProof(ctx context.Context, storeSlug string, data []byte) (*domain.UploadedMedia, error) {
	org, err := s.orgRepo.GetBySlug(ctx, domain.NormalizeSlug(storeSlug))
	if err != nil {
		return nil, err
	}
	key, contentType, err := domain.PrepareImageUpload(org.ID, data, enums.ImageKindPaymentProof)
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

func (s *OrderService) resolvePaymentProofURL(o *domain.Order) {
	if s.storage == nil || o.PaymentProofKey == nil || *o.PaymentProofKey == "" {
		return
	}
	u := s.storage.ResolvePublicURL(*o.PaymentProofKey, enums.PresignedURLExpiryHours*time.Hour)
	if u != "" {
		o.ResolvedPaymentProofURL = &u
	}
}

func (s *OrderService) UpdateStatus(ctx context.Context, orgID, orderID int64, status string) (*domain.Order, error) {
	if err := domain.ValidateOrderStatus(status); err != nil {
		return nil, err
	}
	updated, err := s.orderRepo.UpdateStatus(ctx, orgID, orderID, status)
	if err != nil {
		return nil, err
	}
	s.resolvePaymentProofURL(updated)
	return updated, nil
}

func (s *OrderService) UpdatePaymentStatus(ctx context.Context, orgID, orderID int64, paymentStatus string) (*domain.Order, error) {
	if err := domain.ValidatePaymentStatus(paymentStatus); err != nil {
		return nil, err
	}
	updated, err := s.orderRepo.UpdatePaymentStatus(ctx, orgID, orderID, paymentStatus)
	if err != nil {
		return nil, err
	}
	s.resolvePaymentProofURL(updated)
	return updated, nil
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
	// A quote or an order placed while the store is unpublished would let the WhatsApp
	// agent (or any direct API caller) keep selling through a storefront the owner just
	// turned off — see CatalogService.ensurePublished for the same guarantee on reads.
	if !sf.IsPublished {
		return nil, nil, nil, nil, domain.ErrStorefrontUnpublished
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
