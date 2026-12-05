package domain

import (
	"testing"
	"time"

	"zerebro/internal/enums"
)

func TestBuildOrderQuoteWithDeliveryAndWompiSurcharge(t *testing.T) {
	catalog := Products{
		{
			ID:   10,
			Name: "Pan de Arequipe y Queso",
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

	quote, err := BuildOrderQuote(in, catalog, zone, sf, "America/Bogota", time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Matches lahornilleria.com exact calculation: 4000 + 12000 = 16000; 5% = 800; Total = 16800
	if quote.Subtotal != 4000 || quote.DeliveryCost != 12000 || quote.PaymentFee != 800 || quote.Total != 16800 {
		t.Fatalf("unexpected quote totals: %+v", quote)
	}
}
