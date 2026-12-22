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

// setHour mutates a single weekday's entry in-place (by weekday name) and re-normalizes
// so Ranges and the legacy OpenTime/CloseTime fields stay consistent for the test.
func setHour(cfg *StorefrontConfig, weekday string, isOpen bool, ranges ...TimeRange) {
	for i := range cfg.BusinessHours {
		if cfg.BusinessHours[i].Weekday == weekday {
			cfg.BusinessHours[i].IsOpen = isOpen
			cfg.BusinessHours[i].Ranges = ranges
			cfg.BusinessHours[i].OpenTime = ""
			cfg.BusinessHours[i].CloseTime = ""
			return
		}
	}
}

func TestIsOpenAtHandlesOvernightRangeAcrossMidnight(t *testing.T) {
	cfg := DefaultStorefrontConfig(1, "Bar Nocturno", enums.CategoryRestaurant)
	// 2026-12-11 is a Friday, 2026-12-12 the following Saturday.
	setHour(&cfg, "friday", true, TimeRange{OpenTime: "18:00", CloseTime: "02:00"})
	setHour(&cfg, "saturday", false)
	cfg.Normalize()

	loc, _ := time.LoadLocation("America/Bogota")

	cases := []struct {
		name string
		when time.Time
		want bool
	}{
		{"already in tonight's shift", time.Date(2026, 12, 11, 23, 0, 0, 0, loc), true},
		{"carried over past midnight", time.Date(2026, 12, 12, 1, 0, 0, 0, loc), true},
		{"exactly at the closing boundary", time.Date(2026, 12, 12, 2, 0, 0, 0, loc), true},
		{"one minute after closing, day marked closed", time.Date(2026, 12, 12, 2, 1, 0, 0, loc), false},
		{"mid-morning, well past the carryover", time.Date(2026, 12, 12, 10, 0, 0, 0, loc), false},
		{"before tonight's shift has started", time.Date(2026, 12, 11, 17, 59, 0, 0, loc), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cfg.IsOpenAt(tc.when, "America/Bogota"); got != tc.want {
				t.Fatalf("IsOpenAt(%s) = %v, want %v", tc.when.Format("Mon 15:04"), got, tc.want)
			}
		})
	}
}

func TestIsOpenAtClosedDayDoesNotInheritAPreviousNonOvernightDay(t *testing.T) {
	cfg := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	// Saturday keeps the default 08:00-20:00 (not overnight); Sunday is closed and
	// must not "inherit" any of Saturday's ordinary daytime hours.
	setHour(&cfg, "sunday", false)
	cfg.Normalize()

	loc, _ := time.LoadLocation("America/Bogota")
	sundayMorning := time.Date(2026, 12, 13, 10, 0, 0, 0, loc)
	if cfg.IsOpenAt(sundayMorning, "America/Bogota") {
		t.Fatalf("expected Sunday to stay closed despite Saturday's ordinary hours")
	}
}

func TestIsOpenAtSplitShiftHasAClosedGapAtLunch(t *testing.T) {
	cfg := DefaultStorefrontConfig(1, "Restaurante", enums.CategoryRestaurant)
	setHour(&cfg, "monday", true,
		TimeRange{OpenTime: "08:00", CloseTime: "14:00"},
		TimeRange{OpenTime: "18:00", CloseTime: "22:00"},
	)
	cfg.Normalize()

	loc, _ := time.LoadLocation("America/Bogota")
	cases := []struct {
		name string
		when time.Time
		want bool
	}{
		{"morning shift", time.Date(2026, 12, 7, 10, 0, 0, 0, loc), true},
		{"closed during the lunch gap", time.Date(2026, 12, 7, 15, 0, 0, 0, loc), false},
		{"evening shift", time.Date(2026, 12, 7, 19, 0, 0, 0, loc), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cfg.IsOpenAt(tc.when, "America/Bogota"); got != tc.want {
				t.Fatalf("IsOpenAt(%s) = %v, want %v", tc.when.Format("Mon 15:04"), got, tc.want)
			}
		})
	}
}

func TestNextOpeningAtSkipsClosedDays(t *testing.T) {
	cfg := DefaultStorefrontConfig(1, "Tienda", enums.CategoryRetail)
	setHour(&cfg, "monday", false)
	setHour(&cfg, "tuesday", false)
	setHour(&cfg, "wednesday", true, TimeRange{OpenTime: "09:00", CloseTime: "17:00"})
	cfg.Normalize()

	loc, _ := time.LoadLocation("America/Bogota")
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, loc) // Monday, closed

	got := cfg.NextOpeningAt(now, "America/Bogota")
	if got == nil {
		t.Fatal("expected a next opening time, got nil")
	}
	want := time.Date(2026, 12, 9, 9, 0, 0, 0, loc) // Wednesday 09:00
	if !got.Equal(want) {
		t.Fatalf("expected next opening %s, got %s", want, got)
	}
}

func TestNextOpeningAtReturnsNilWhenEntireWeekIsClosed(t *testing.T) {
	cfg := DefaultStorefrontConfig(1, "Tienda Cerrada", enums.CategoryRetail)
	for _, wd := range enums.WeekdaysOrder {
		setHour(&cfg, wd, false)
	}
	cfg.Normalize()

	loc, _ := time.LoadLocation("America/Bogota")
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, loc)

	if got := cfg.NextOpeningAt(now, "America/Bogota"); got != nil {
		t.Fatalf("expected nil when no day is ever open, got %s", got)
	}
}

func TestNextOpeningAtReturnsNowWhenAlreadyOpen(t *testing.T) {
	cfg := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	cfg.Normalize()

	loc, _ := time.LoadLocation("America/Bogota")
	now := time.Date(2026, 12, 7, 14, 0, 0, 0, loc) // Monday 14:00, within default hours

	got := cfg.NextOpeningAt(now, "America/Bogota")
	if got == nil || !got.Equal(now) {
		t.Fatalf("expected NextOpeningAt to return now (%s) when already open, got %v", now, got)
	}
}

func TestStorefrontLayoutNormalizeDropsUnknownSections(t *testing.T) {
	l := StorefrontLayout{Sections: []LayoutSection{
		{ID: "hero", Visible: true, Size: "normal"},
		{ID: "a-section-from-a-future-version", Visible: true, Size: "normal"},
	}}
	l.Normalize()

	for _, s := range l.Sections {
		if s.ID == "a-section-from-a-future-version" {
			t.Fatalf("expected unknown section to be dropped, got %+v", l.Sections)
		}
	}
}

func TestStorefrontLayoutNormalizeAppendsMissingDefaultSections(t *testing.T) {
	l := StorefrontLayout{Sections: []LayoutSection{
		{ID: enums.LayoutSectionHero, Visible: true, Size: "normal"},
	}}
	l.Normalize()

	if len(l.Sections) != len(enums.DefaultLayoutOrder) {
		t.Fatalf("expected all %d default sections present, got %d: %+v",
			len(enums.DefaultLayoutOrder), len(l.Sections), l.Sections)
	}
	for _, id := range enums.DefaultLayoutOrder {
		found := false
		for _, s := range l.Sections {
			if s.ID == id {
				found = true
				if !s.Visible {
					t.Fatalf("expected auto-appended section %q to be visible", id)
				}
			}
		}
		if !found {
			t.Fatalf("expected default section %q to be appended, got %+v", id, l.Sections)
		}
	}
}

func TestStorefrontLayoutNormalizeDropsDuplicatesKeepingFirst(t *testing.T) {
	l := StorefrontLayout{Sections: []LayoutSection{
		{ID: enums.LayoutSectionHero, Visible: false, Size: "large"},
		{ID: enums.LayoutSectionHero, Visible: true, Size: "normal"},
	}}
	l.Normalize()

	count := 0
	var kept LayoutSection
	for _, s := range l.Sections {
		if s.ID == enums.LayoutSectionHero {
			count++
			kept = s
		}
	}
	if count != 1 {
		t.Fatalf("expected exactly one hero section after de-duplication, got %d", count)
	}
	if kept.Visible || kept.Size != "large" {
		t.Fatalf("expected the first occurrence to be kept (Visible=false, Size=large), got %+v", kept)
	}
}

func TestStorefrontLayoutNormalizeFillsEmptySizeAndForcesCatalogVisible(t *testing.T) {
	l := StorefrontLayout{Sections: []LayoutSection{
		{ID: enums.LayoutSectionCatalog, Visible: false, Size: ""},
	}}
	l.Normalize()

	var catalog LayoutSection
	for _, s := range l.Sections {
		if s.ID == enums.LayoutSectionCatalog {
			catalog = s
		}
	}
	if !catalog.Visible {
		t.Fatalf("expected catalog section to be forced visible, got %+v", catalog)
	}
	if catalog.Size != enums.LayoutSizeNormal {
		t.Fatalf("expected empty size to default to %q, got %q", enums.LayoutSizeNormal, catalog.Size)
	}
}

func TestStorefrontConfigValidateRejectsInvalidLayoutSize(t *testing.T) {
	cfg := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	cfg.Normalize()
	cfg.Layout.Sections[0].Size = "huge"

	if err := cfg.Validate(); err != ErrInvalidLayout {
		t.Fatalf("expected ErrInvalidLayout, got %v", err)
	}
}

func TestStorefrontConfigValidateRejectsSizeNotAllowedForSection(t *testing.T) {
	cfg := DefaultStorefrontConfig(1, "Panadería", enums.CategoryBakery)
	cfg.Normalize()
	for i := range cfg.Layout.Sections {
		if cfg.Layout.Sections[i].ID == enums.LayoutSectionSearch {
			cfg.Layout.Sections[i].Size = enums.LayoutSizeLarge
		}
	}

	if err := cfg.Validate(); err != ErrInvalidLayout {
		t.Fatalf("expected ErrInvalidLayout for a size the section doesn't support, got %v", err)
	}
}

func TestSocialLinksNormalize(t *testing.T) {
	cases := []struct {
		name string
		in   SocialLinks
		want SocialLinks
	}{
		{
			name: "bare handles become canonical URLs",
			in: SocialLinks{
				WhatsApp:  "3001234567",
				Instagram: "@panaderia",
				Facebook:  "panaderia.co",
				TikTok:    "@panaderia",
			},
			want: SocialLinks{
				WhatsApp:  "https://wa.me/3001234567",
				Instagram: "https://instagram.com/panaderia",
				Facebook:  "https://facebook.com/panaderia.co",
				TikTok:    "https://www.tiktok.com/@panaderia",
			},
		},
		{
			name: "whatsapp strips formatting punctuation from a phone number",
			in:   SocialLinks{WhatsApp: "+57 300 123 4567"},
			want: SocialLinks{WhatsApp: "https://wa.me/573001234567"},
		},
		{
			name: "a full URL is left untouched",
			in:   SocialLinks{Instagram: "https://instagram.com/panaderia"},
			want: SocialLinks{Instagram: "https://instagram.com/panaderia"},
		},
		{
			name: "empty fields stay empty",
			in:   SocialLinks{},
			want: SocialLinks{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.in
			got.Normalize()
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
