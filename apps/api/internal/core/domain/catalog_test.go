package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"zerebro/internal/enums"
)

func TestProductSlugAndPromotionMath(t *testing.T) {
	p := Product{
		Name: "Pan de Arequipe y Queso (Pequeño)",
		Variants: ProductVariants{
			{Label: "Porción", Price: 10000, IsActive: true},
		},
		Promotion: ProductPromotion{
			Enabled:       true,
			DiscountType:  enums.PromoDiscountPercentage,
			DiscountValue: 20,
			ScheduleType:  enums.PromoScheduleScheduled,
			Days:          []string{"monday"},
		},
	}
	p.Normalize()
	if err := p.Validate(); err != nil {
		t.Fatalf("expected valid product, got %v", err)
	}
	if p.Slug != "pan-de-arequipe-y-queso-pequeno" {
		t.Fatalf("unexpected slug: %q", p.Slug)
	}

	loc, _ := time.LoadLocation("America/Bogota")
	monday := time.Date(2026, 12, 7, 10, 0, 0, 0, loc)
	tuesday := time.Date(2026, 12, 8, 10, 0, 0, 0, loc)

	if got := p.Promotion.ApplyTo(10000, monday, "America/Bogota"); got != 8000 {
		t.Fatalf("expected 8000 on Monday promo, got %v", got)
	}
	if got := p.Promotion.ApplyTo(10000, tuesday, "America/Bogota"); got != 10000 {
		t.Fatalf("expected 10000 on Tuesday (no promo), got %v", got)
	}
}

func TestProductPromotionLabel(t *testing.T) {
	loc, _ := time.LoadLocation("America/Bogota")
	monday := time.Date(2026, 12, 7, 10, 0, 0, 0, loc)
	tuesday := time.Date(2026, 12, 8, 10, 0, 0, 0, loc)

	cases := []struct {
		name string
		pr   ProductPromotion
		when time.Time
		want string
	}{
		{"disabled", ProductPromotion{Enabled: false, DiscountType: enums.PromoDiscountPercentage, DiscountValue: 20}, monday, ""},
		{"percentage", ProductPromotion{Enabled: true, DiscountType: enums.PromoDiscountPercentage, DiscountValue: 20}, monday, "-20%"},
		{"fixed", ProductPromotion{Enabled: true, DiscountType: enums.PromoDiscountFixed, DiscountValue: 3000}, monday, "-$3.000"},
		{"fixed six figures", ProductPromotion{Enabled: true, DiscountType: enums.PromoDiscountFixed, DiscountValue: 1250000}, monday, "-$1.250.000"},
		{
			"scheduled but not today: no badge even though enabled",
			ProductPromotion{
				Enabled:       true,
				DiscountType:  enums.PromoDiscountPercentage,
				DiscountValue: 20,
				ScheduleType:  enums.PromoScheduleScheduled,
				Days:          []string{"monday"},
			},
			tuesday,
			"",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.pr.Label(tc.when, "America/Bogota"); got != tc.want {
				t.Fatalf("Label() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestProductWithActiveVariantsOnlyKeepsOnlyActiveVariants(t *testing.T) {
	p := Product{
		ID: 1,
		Variants: ProductVariants{
			{ID: 1, Label: "Personal", IsActive: true},
			{ID: 2, Label: "Grande", IsActive: false},
		},
	}
	got := p.WithActiveVariantsOnly()
	if len(got.Variants) != 1 || got.Variants[0].ID != 1 {
		t.Fatalf("expected only the active variant to remain, got %+v", got.Variants)
	}
}

func TestProductsWithActiveVariantsOnlyDropsFullySoldOutProducts(t *testing.T) {
	products := Products{
		{
			ID: 1,
			Variants: ProductVariants{
				{ID: 1, IsActive: true},
			},
		},
		{
			// Every variant turned off: nothing sellable, must be excluded entirely.
			ID: 2,
			Variants: ProductVariants{
				{ID: 2, IsActive: false},
			},
		},
	}
	got := products.WithActiveVariantsOnly()
	if len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("expected only product 1 to survive, got %+v", got)
	}
}

func TestDeliveryZoneFuzzyMatchingAndFreeShipping(t *testing.T) {
	freeAt := 80000.0
	zones := DeliveryZones{
		{
			ID:                    1,
			Name:                  "Chicó",
			Cost:                  12000,
			FreeShippingThreshold: &freeAt,
			IsActive:              true,
			Aliases:               []string{"Chico Norte", "El Chico"},
		},
		{
			ID:       2,
			Name:     "Bocagrande",
			Cost:     13000,
			IsActive: true,
		},
	}

	matched, ok := zones.MatchByName("Barrio Chico Norte")
	if !ok || matched.ID != 1 {
		t.Fatalf("expected match for 'Barrio Chico Norte' -> Chicó, got %v %v", matched, ok)
	}

	if cost := matched.ShippingCostFor(50000); cost != 12000 {
		t.Fatalf("expected shipping 12000, got %v", cost)
	}
	if cost := matched.ShippingCostFor(90000); cost != 0 {
		t.Fatalf("expected free shipping above 80000, got %v", cost)
	}
}

func TestPrepareProductImageUpload(t *testing.T) {
	if _, _, err := PrepareProductImageUpload(1, nil); !errors.Is(err, ErrImageRequired) {
		t.Fatalf("expected ErrImageRequired, got %v", err)
	}

	if _, _, err := PrepareProductImageUpload(1, []byte("not an image")); !errors.Is(err, ErrInvalidImageType) {
		t.Fatalf("expected ErrInvalidImageType, got %v", err)
	}

	oversized := make([]byte, enums.MaxProductImageBytes+1)
	if _, _, err := PrepareProductImageUpload(1, oversized); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("expected ErrImageTooLarge, got %v", err)
	}

	pngHeader := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13}
	key, contentType, err := PrepareProductImageUpload(42, pngHeader)
	if err != nil {
		t.Fatalf("expected valid PNG upload, got %v", err)
	}
	if contentType != "image/png" {
		t.Fatalf("expected image/png, got %q", contentType)
	}
	if !strings.HasPrefix(key, "orgs/42/products/") || !strings.HasSuffix(key, ".png") {
		t.Fatalf("unexpected key format: %q", key)
	}
}
