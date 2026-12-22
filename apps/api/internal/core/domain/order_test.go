package domain

import (
	"errors"
	"testing"
	"time"

	"zerebro/internal/enums"
)

func pizzaWithModifierGroups() Product {
	return Product{
		ID:       20,
		Name:     "Pizza Margarita",
		IsActive: true,
		Variants: ProductVariants{
			{ID: 200, Label: "Mediana", Price: 25000, IsActive: true},
		},
		ModifierGroups: ModifierGroups{
			{
				ID:         1,
				Name:       "Tamaño de masa",
				MinSelect:  1,
				MaxSelect:  1,
				IsRequired: true,
				Modifiers: []Modifier{
					{ID: 10, Name: "Delgada", PriceDelta: 0, IsActive: true},
					{ID: 11, Name: "Gruesa", PriceDelta: 2000, IsActive: true},
					{ID: 12, Name: "Descontinuada", PriceDelta: 0, IsActive: false},
				},
			},
			{
				ID:         2,
				Name:       "Adiciones",
				MinSelect:  0,
				MaxSelect:  2,
				IsRequired: false,
				Modifiers: []Modifier{
					{ID: 20, Name: "Queso extra", PriceDelta: 3000, IsActive: true},
					{ID: 21, Name: "Champiñones", PriceDelta: 2500, IsActive: true},
					{ID: 22, Name: "Jamón", PriceDelta: 2500, IsActive: true},
				},
			},
		},
	}
}

func TestBuildOrderQuoteRejectsInactiveProduct(t *testing.T) {
	prod := pizzaWithModifierGroups()
	prod.IsActive = false
	catalog := Products{prod}
	sf, now := baseQuoteInputs()

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		Items: []OrderItemInput{
			{ProductID: 20, VariantID: 200, Quantity: 1, SelectedModifiers: []SelectedModifier{{ModifierID: 10}}},
		},
	}

	if _, err := BuildOrderQuote(in, catalog, nil, sf, "America/Bogota", now, nil, 0); !errors.Is(err, ErrProductUnavailable) {
		t.Fatalf("expected ErrProductUnavailable, got %v", err)
	}
}

func TestBuildOrderQuoteRejectsInactiveVariant(t *testing.T) {
	prod := pizzaWithModifierGroups()
	// Personal size sold out; the product itself (and its other sizes) stay orderable.
	prod.Variants = append(prod.Variants, ProductVariant{ID: 201, Label: "Grande", Price: 38000, IsActive: false})
	catalog := Products{prod}
	sf, now := baseQuoteInputs()

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		Items: []OrderItemInput{
			{ProductID: 20, VariantID: 201, Quantity: 1, SelectedModifiers: []SelectedModifier{{ModifierID: 10}}},
		},
	}

	if _, err := BuildOrderQuote(in, catalog, nil, sf, "America/Bogota", now, nil, 0); !errors.Is(err, ErrVariantUnavailable) {
		t.Fatalf("expected ErrVariantUnavailable, got %v", err)
	}
}

func baseQuoteInputs() (StorefrontConfig, time.Time) {
	sf := DefaultStorefrontConfig(1, "Pizzería Test", enums.CategoryRestaurant)
	return sf, time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
}

func TestBuildOrderQuoteRejectsManipulatedModifierPrice(t *testing.T) {
	catalog := Products{pizzaWithModifierGroups()}
	sf, now := baseQuoteInputs()

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		Items: []OrderItemInput{
			{
				ProductID: 20,
				VariantID: 200,
				Quantity:  1,
				SelectedModifiers: []SelectedModifier{
					// A crafted client sends the "Delgada" modifier (real price 0) but
					// claims a large negative price_delta to discount the order.
					{ModifierID: 10, Name: "Delgada", PriceDelta: -50000},
				},
			},
		},
	}

	quote, err := BuildOrderQuote(in, catalog, nil, sf, "America/Bogota", now, nil, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// The server must use its own price (0), never the client's -50000.
	if quote.Subtotal != 25000 {
		t.Fatalf("expected subtotal to ignore client-supplied price_delta, got %v", quote.Subtotal)
	}
}

func TestBuildOrderQuoteRejectsModifierFromAnotherProduct(t *testing.T) {
	catalog := Products{pizzaWithModifierGroups()}
	sf, now := baseQuoteInputs()

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		Items: []OrderItemInput{
			{
				ProductID: 20,
				VariantID: 200,
				Quantity:  1,
				SelectedModifiers: []SelectedModifier{
					{ModifierID: 9999, Name: "No existe", PriceDelta: 0},
				},
			},
		},
	}

	if _, err := BuildOrderQuote(in, catalog, nil, sf, "America/Bogota", now, nil, 0); !errors.Is(err, ErrInvalidModifierSelection) {
		t.Fatalf("expected ErrInvalidModifierSelection, got %v", err)
	}
}

func TestBuildOrderQuoteRejectsInactiveModifier(t *testing.T) {
	catalog := Products{pizzaWithModifierGroups()}
	sf, now := baseQuoteInputs()

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		Items: []OrderItemInput{
			{
				ProductID: 20,
				VariantID: 200,
				Quantity:  1,
				SelectedModifiers: []SelectedModifier{
					{ModifierID: 12, Name: "Descontinuada", PriceDelta: 0},
				},
			},
		},
	}

	if _, err := BuildOrderQuote(in, catalog, nil, sf, "America/Bogota", now, nil, 0); !errors.Is(err, ErrInvalidModifierSelection) {
		t.Fatalf("expected ErrInvalidModifierSelection, got %v", err)
	}
}

func TestBuildOrderQuoteRejectsEmptyRequiredModifierGroup(t *testing.T) {
	catalog := Products{pizzaWithModifierGroups()}
	sf, now := baseQuoteInputs()

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		Items: []OrderItemInput{
			{ProductID: 20, VariantID: 200, Quantity: 1},
		},
	}

	if _, err := BuildOrderQuote(in, catalog, nil, sf, "America/Bogota", now, nil, 0); !errors.Is(err, ErrModifierGroupRequired) {
		t.Fatalf("expected ErrModifierGroupRequired, got %v", err)
	}
}

func TestBuildOrderQuoteRejectsExceedingMaxSelect(t *testing.T) {
	catalog := Products{pizzaWithModifierGroups()}
	sf, now := baseQuoteInputs()

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		Items: []OrderItemInput{
			{
				ProductID: 20,
				VariantID: 200,
				Quantity:  1,
				SelectedModifiers: []SelectedModifier{
					{ModifierID: 10, Name: "Delgada", PriceDelta: 0},
					{ModifierID: 20, Name: "Queso extra", PriceDelta: 3000},
					{ModifierID: 21, Name: "Champiñones", PriceDelta: 2500},
					{ModifierID: 22, Name: "Jamón", PriceDelta: 2500},
				},
			},
		},
	}

	if _, err := BuildOrderQuote(in, catalog, nil, sf, "America/Bogota", now, nil, 0); !errors.Is(err, ErrModifierSelectionOutOfRange) {
		t.Fatalf("expected ErrModifierSelectionOutOfRange, got %v", err)
	}
}

func TestBuildOrderQuoteAcceptsValidModifierSelection(t *testing.T) {
	catalog := Products{pizzaWithModifierGroups()}
	sf, now := baseQuoteInputs()

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		Items: []OrderItemInput{
			{
				ProductID: 20,
				VariantID: 200,
				Quantity:  1,
				SelectedModifiers: []SelectedModifier{
					{ModifierID: 11, Name: "cualquier cosa", PriceDelta: 0}, // Gruesa, +2000
					{ModifierID: 20, Name: "cualquier cosa", PriceDelta: 0}, // Queso extra, +3000
				},
			},
		},
	}

	quote, err := BuildOrderQuote(in, catalog, nil, sf, "America/Bogota", now, nil, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quote.Subtotal != 30000 {
		t.Fatalf("expected subtotal 25000+2000+3000=30000, got %v", quote.Subtotal)
	}
	if quote.Items[0].SelectedModifiers[0].Name != "Gruesa" || quote.Items[0].SelectedModifiers[1].Name != "Queso extra" {
		t.Fatalf("expected resolved modifier names from catalog, got %+v", quote.Items[0].SelectedModifiers)
	}
}

func TestBuildOrderQuoteWithDeliveryAndWompiSurcharge(t *testing.T) {
	catalog := Products{
		{
			ID:       10,
			Name:     "Pan de Arequipe y Queso",
			IsActive: true,
			Variants: ProductVariants{
				{ID: 100, Label: "Unidad", Price: 4000, IsActive: true},
			},
		},
	}
	zone := &DeliveryZone{ID: 1, Name: "13 de Junio", Cost: 12000, IsActive: true}
	sf := DefaultStorefrontConfig(1, "La Hornillería", enums.CategoryBakery)
	sf.PaymentMethods.WompiEnabled = true
	sf.PaymentMethods.WompiSurchargePercent = 5

	in := CreateOrderInput{
		CustomerName:    "Juan",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentDelivery,
		DeliveryZoneID:  &zone.ID,
		PaymentMethod:   enums.PaymentMethodWompi,
		Items: []OrderItemInput{
			{ProductID: 10, VariantID: 100, Quantity: 1},
		},
	}

	quote, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now(), nil, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Matches lahornilleria.com exact calculation: 4000 + 12000 = 16000; 5% = 800; Total = 16800
	if quote.Subtotal != 4000 || quote.DeliveryCost != 12000 || quote.PaymentFee != 800 || quote.Total != 16800 {
		t.Fatalf("unexpected quote totals: %+v", quote)
	}
}

func TestValidateOrderForCreationRejectsImmediateOrderWhenClosed(t *testing.T) {
	sf := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	loc, _ := time.LoadLocation("America/Bogota")
	closedMoment := time.Date(2026, 12, 7, 22, 30, 0, 0, loc) // Monday 22:30, outside 08:00-20:00

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
	}
	quote := &OrderQuote{MeetsZoneMinimum: true}

	if err := ValidateOrderForCreation(in, quote, nil, sf, closedMoment, "America/Bogota"); !errors.Is(err, ErrStoreClosed) {
		t.Fatalf("expected ErrStoreClosed, got %v", err)
	}
}

func TestValidateOrderForCreationRejectsSchedulingWhenDisabled(t *testing.T) {
	sf := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	sf.FulfillmentModes.ScheduledEnabled = false
	loc, _ := time.LoadLocation("America/Bogota")
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, loc)
	scheduledFor := time.Date(2026, 12, 7, 15, 0, 0, 0, loc)

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		ScheduledFor:    &scheduledFor,
	}
	quote := &OrderQuote{MeetsZoneMinimum: true}

	if err := ValidateOrderForCreation(in, quote, nil, sf, now, "America/Bogota"); !errors.Is(err, ErrSchedulingDisabled) {
		t.Fatalf("expected ErrSchedulingDisabled, got %v", err)
	}
}

func TestValidateOrderForCreationRejectsSchedulingOutsideHours(t *testing.T) {
	sf := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	sf.FulfillmentModes.ScheduledEnabled = true
	loc, _ := time.LoadLocation("America/Bogota")
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, loc)
	scheduledFor := time.Date(2026, 12, 7, 23, 0, 0, 0, loc) // 23:00, outside 08:00-20:00

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		ScheduledFor:    &scheduledFor,
	}
	quote := &OrderQuote{MeetsZoneMinimum: true}

	if err := ValidateOrderForCreation(in, quote, nil, sf, now, "America/Bogota"); !errors.Is(err, ErrScheduleOutsideHours) {
		t.Fatalf("expected ErrScheduleOutsideHours, got %v", err)
	}
}

func TestValidateOrderForCreationRejectsSchedulingInThePast(t *testing.T) {
	sf := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	sf.FulfillmentModes.ScheduledEnabled = true
	loc, _ := time.LoadLocation("America/Bogota")
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, loc)
	scheduledFor := time.Date(2026, 12, 7, 9, 0, 0, 0, loc) // before now

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		ScheduledFor:    &scheduledFor,
	}
	quote := &OrderQuote{MeetsZoneMinimum: true}

	if err := ValidateOrderForCreation(in, quote, nil, sf, now, "America/Bogota"); !errors.Is(err, ErrScheduleInPast) {
		t.Fatalf("expected ErrScheduleInPast, got %v", err)
	}
}

func TestValidateOrderForCreationAcceptsValidSchedulingWhileClosed(t *testing.T) {
	sf := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	sf.FulfillmentModes.ScheduledEnabled = true
	loc, _ := time.LoadLocation("America/Bogota")
	now := time.Date(2026, 12, 7, 22, 30, 0, 0, loc)        // Monday 22:30, closed right now
	scheduledFor := time.Date(2026, 12, 8, 9, 0, 0, 0, loc) // Tuesday 09:00, inside hours

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
		ScheduledFor:    &scheduledFor,
	}
	quote := &OrderQuote{MeetsZoneMinimum: true}

	if err := ValidateOrderForCreation(in, quote, nil, sf, now, "America/Bogota"); err != nil {
		t.Fatalf("expected a valid scheduled order to be accepted despite the store being closed right now, got %v", err)
	}
}

func TestValidateOrderForCreationAcceptsImmediateOrderWhenOpen(t *testing.T) {
	sf := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	loc, _ := time.LoadLocation("America/Bogota")
	now := time.Date(2026, 12, 7, 14, 0, 0, 0, loc) // Monday 14:00, within hours

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentPickup,
		PaymentMethod:   enums.PaymentMethodCash,
	}
	quote := &OrderQuote{MeetsZoneMinimum: true}

	if err := ValidateOrderForCreation(in, quote, nil, sf, now, "America/Bogota"); err != nil {
		t.Fatalf("expected immediate order to be accepted while the store is open, got %v", err)
	}
}

func TestBuildOrderQuoteSurfacesFreeShippingProgress(t *testing.T) {
	catalog := Products{
		{
			ID:       30,
			Name:     "Torta",
			IsActive: true,
			Variants: ProductVariants{{ID: 300, Label: "Mediana", Price: 20000, IsActive: true}},
		},
	}
	freeAt := 80000.0
	zone := &DeliveryZone{ID: 1, Name: "Chicó", Cost: 12000, FreeShippingThreshold: &freeAt, IsActive: true}
	sf := DefaultStorefrontConfig(1, "Pastelería", enums.CategoryBakery)

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentDelivery,
		DeliveryZoneID:  &zone.ID,
		PaymentMethod:   enums.PaymentMethodCash,
		Items:           []OrderItemInput{{ProductID: 30, VariantID: 300, Quantity: 1}}, // 20000, below threshold
	}

	quote, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now(), nil, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quote.FreeShippingThreshold == nil || *quote.FreeShippingThreshold != freeAt {
		t.Fatalf("expected FreeShippingThreshold %v, got %v", freeAt, quote.FreeShippingThreshold)
	}
	if quote.MissingForFreeShipping != 60000 {
		t.Fatalf("expected 60000 missing for free shipping, got %v", quote.MissingForFreeShipping)
	}
	if quote.DeliveryCost != 12000 {
		t.Fatalf("expected regular delivery cost while below threshold, got %v", quote.DeliveryCost)
	}

	in.Items = []OrderItemInput{{ProductID: 30, VariantID: 300, Quantity: 5}} // 100000, above threshold
	quote2, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now(), nil, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quote2.MissingForFreeShipping != 0 {
		t.Fatalf("expected 0 missing once past the threshold, got %v", quote2.MissingForFreeShipping)
	}
	if quote2.DeliveryCost != 0 {
		t.Fatalf("expected free delivery once past the threshold, got %v", quote2.DeliveryCost)
	}
}

func TestBuildOrderQuoteOmitsFreeShippingThresholdWhenZoneHasNone(t *testing.T) {
	catalog := Products{
		{
			ID:       31,
			Name:     "Torta",
			IsActive: true,
			Variants: ProductVariants{{ID: 310, Label: "Mediana", Price: 20000, IsActive: true}},
		},
	}
	zone := &DeliveryZone{ID: 2, Name: "Centro", Cost: 8000, IsActive: true}
	sf := DefaultStorefrontConfig(1, "Pastelería", enums.CategoryBakery)

	in := CreateOrderInput{
		CustomerName:    "Ana",
		CustomerPhone:   "+573001234567",
		FulfillmentType: enums.FulfillmentDelivery,
		DeliveryZoneID:  &zone.ID,
		PaymentMethod:   enums.PaymentMethodCash,
		Items:           []OrderItemInput{{ProductID: 31, VariantID: 310, Quantity: 1}},
	}

	quote, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now(), nil, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quote.FreeShippingThreshold != nil {
		t.Fatalf("expected nil threshold for a zone with none configured, got %v", *quote.FreeShippingThreshold)
	}
}

func cakeCatalogAndZone() (Products, *DeliveryZone, StorefrontConfig) {
	catalog := Products{
		{
			ID:       40,
			Name:     "Torta",
			IsActive: true,
			Variants: ProductVariants{{ID: 400, Label: "Mediana", Price: 20000, IsActive: true}},
		},
	}
	zone := &DeliveryZone{ID: 5, Name: "Chicó", Cost: 12000, IsActive: true}
	sf := DefaultStorefrontConfig(1, "Pastelería", enums.CategoryBakery)
	return catalog, zone, sf
}

func TestBuildOrderQuoteAppliesPercentageCoupon(t *testing.T) {
	catalog, zone, sf := cakeCatalogAndZone()
	coupon := &Coupon{ID: 1, Code: "BIENVENIDA20", DiscountType: enums.CouponDiscountPercentage, DiscountValue: 20, IsActive: true}

	in := CreateOrderInput{
		CustomerName: "Ana", CustomerPhone: "+573001234567",
		FulfillmentType: enums.FulfillmentDelivery, DeliveryZoneID: &zone.ID,
		PaymentMethod: enums.PaymentMethodCash,
		Items:         []OrderItemInput{{ProductID: 40, VariantID: 400, Quantity: 1}}, // subtotal 20000
	}

	quote, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now(), coupon, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quote.Discount != 4000 {
		t.Fatalf("expected discount 4000 (20%% of 20000), got %v", quote.Discount)
	}
	if quote.AppliedCoupon == nil || quote.AppliedCoupon.Code != "BIENVENIDA20" {
		t.Fatalf("expected AppliedCoupon to be set, got %+v", quote.AppliedCoupon)
	}
	// subtotal 20000 + delivery 12000 - discount 4000 = 28000
	if quote.Total != 28000 {
		t.Fatalf("expected total 28000, got %v", quote.Total)
	}
}

func TestBuildOrderQuoteAppliesFreeDeliveryCoupon(t *testing.T) {
	catalog, zone, sf := cakeCatalogAndZone()
	coupon := &Coupon{ID: 2, Code: "ENVIOGRATIS", DiscountType: enums.CouponDiscountFreeDelivery, IsActive: true}

	in := CreateOrderInput{
		CustomerName: "Ana", CustomerPhone: "+573001234567",
		FulfillmentType: enums.FulfillmentDelivery, DeliveryZoneID: &zone.ID,
		PaymentMethod: enums.PaymentMethodCash,
		Items:         []OrderItemInput{{ProductID: 40, VariantID: 400, Quantity: 1}},
	}

	quote, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now(), coupon, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quote.Discount != 12000 {
		t.Fatalf("expected discount equal to delivery cost (12000), got %v", quote.Discount)
	}
	// subtotal 20000 + delivery 12000 - discount 12000 = 20000 (delivery effectively free)
	if quote.Total != 20000 {
		t.Fatalf("expected total 20000 with free delivery, got %v", quote.Total)
	}
}

func TestBuildOrderQuoteRejectsExpiredCoupon(t *testing.T) {
	catalog, zone, sf := cakeCatalogAndZone()
	ended := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	coupon := &Coupon{ID: 3, Code: "VIEJO", DiscountType: enums.CouponDiscountFixed, DiscountValue: 1000, IsActive: true, EndsAt: &ended}

	in := CreateOrderInput{
		CustomerName: "Ana", CustomerPhone: "+573001234567",
		FulfillmentType: enums.FulfillmentDelivery, DeliveryZoneID: &zone.ID,
		PaymentMethod: enums.PaymentMethodCash,
		Items:         []OrderItemInput{{ProductID: 40, VariantID: 400, Quantity: 1}},
	}

	if _, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now(), coupon, 0); !errors.Is(err, ErrCouponExpired) {
		t.Fatalf("expected ErrCouponExpired, got %v", err)
	}
}

func TestBuildOrderQuoteRejectsCouponAlreadyUsedByThisCustomer(t *testing.T) {
	catalog, zone, sf := cakeCatalogAndZone()
	limit := 1
	coupon := &Coupon{ID: 4, Code: "UNAVEZ", DiscountType: enums.CouponDiscountFixed, DiscountValue: 1000, IsActive: true, PerCustomerLimit: &limit}

	in := CreateOrderInput{
		CustomerName: "Ana", CustomerPhone: "+573001234567",
		FulfillmentType: enums.FulfillmentDelivery, DeliveryZoneID: &zone.ID,
		PaymentMethod: enums.PaymentMethodCash,
		Items:         []OrderItemInput{{ProductID: 40, VariantID: 400, Quantity: 1}},
	}

	// This same customer has already redeemed it once (couponCustomerUses = 1).
	if _, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now(), coupon, 1); !errors.Is(err, ErrCouponCustomerLimit) {
		t.Fatalf("expected ErrCouponCustomerLimit, got %v", err)
	}
}

func TestBuildOrderQuoteCouponNeverDiscountsBelowDeliveryCost(t *testing.T) {
	// A fixed coupon far larger than the subtotal must not eat into delivery: the
	// discount caps at subtotal, so delivery is still charged in full.
	catalog, zone, sf := cakeCatalogAndZone()
	coupon := &Coupon{ID: 5, Code: "MEGA", DiscountType: enums.CouponDiscountFixed, DiscountValue: 100000, IsActive: true}

	in := CreateOrderInput{
		CustomerName: "Ana", CustomerPhone: "+573001234567",
		FulfillmentType: enums.FulfillmentDelivery, DeliveryZoneID: &zone.ID,
		PaymentMethod: enums.PaymentMethodCash,
		Items:         []OrderItemInput{{ProductID: 40, VariantID: 400, Quantity: 1}}, // subtotal 20000
	}

	quote, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now(), coupon, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quote.Discount != 20000 {
		t.Fatalf("expected discount capped at subtotal (20000), got %v", quote.Discount)
	}
	// subtotal 20000 + delivery 12000 - discount 20000 = 12000 (merchandise free, delivery still charged)
	if quote.Total != 12000 {
		t.Fatalf("expected total 12000 (delivery still charged in full), got %v", quote.Total)
	}
}
