package domain

import (
	"testing"
	"time"

	"zerebro/internal/enums"
)

func TestNormalizeAndValidateSlug(t *testing.T) {
	if got := NormalizeSlug("  La_Hornilleria  --  CO "); got != "la-hornilleria-co" {
		t.Fatalf("expected la-hornilleria-co, got %q", got)
	}

	if err := ValidateSlug("la-hornilleria"); err != nil {
		t.Fatalf("expected valid slug, got %v", err)
	}

	if err := ValidateSlug("app"); err != ErrOrgSlugReserved {
		t.Fatalf("expected ErrOrgSlugReserved for 'app', got %v", err)
	}

	if err := ValidateSlug("ab"); err != ErrOrgSlugInvalid {
		t.Fatalf("expected ErrOrgSlugInvalid for 'ab', got %v", err)
	}
}

func TestStorefrontConfigValidationAndHours(t *testing.T) {
	cfg := DefaultStorefrontConfig(1, "La Hornillería", enums.CategoryBakery)
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected default storefront config to be valid, got %v", err)
	}

	cfg.Typography.DisplayFont = "  Playfair Display  "
	cfg.Typography.BodyFont = "   "
	cfg.Normalize()
	if cfg.Typography.DisplayFont != "Playfair Display" || cfg.Typography.BodyFont != enums.DefaultBodyFont {
		t.Fatalf("unexpected normalized typography: %+v", cfg.Typography)
	}

	cfg.Colors.Primary = "not-a-color"
	if err := cfg.Validate(); err != ErrInvalidHexColor {
		t.Fatalf("expected ErrInvalidHexColor, got %v", err)
	}

	cfg = DefaultStorefrontConfig(1, "La Hornillería", enums.CategoryBakery)
	loc, _ := time.LoadLocation("America/Bogota")
	openMoment := time.Date(2026, 12, 7, 14, 0, 0, 0, loc) // Monday 14:00
	if !cfg.IsOpenAt(openMoment, "America/Bogota") {
		t.Fatalf("expected store to be open at 14:00")
	}

	closedMoment := time.Date(2026, 12, 7, 22, 30, 0, 0, loc) // Monday 22:30
	if cfg.IsOpenAt(closedMoment, "America/Bogota") {
		t.Fatalf("expected store to be closed at 22:30")
	}
}
