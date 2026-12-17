package domain

import (
	"regexp"
	"strings"
	"time"

	"zerebro/internal/enums"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
var domainPattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,}$`)

type CustomDomain struct {
	ID                int64
	OrgID             int64
	Domain            string
	Status            string
	VerificationToken string
	VerifiedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func NormalizeCustomDomain(raw string) string {
	d := strings.ToLower(strings.TrimSpace(raw))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.TrimSuffix(d, "/")
	if idx := strings.Index(d, "/"); idx > 0 {
		d = d[:idx]
	}
	return d
}

func ValidateCustomDomain(domain, rootDomain string) error {
	if !domainPattern.MatchString(domain) {
		return ErrBadInput
	}
	root := strings.ToLower(strings.TrimSpace(rootDomain))
	if root != "" && (domain == root || strings.HasSuffix(domain, "."+root)) {
		return ErrBadInput
	}
	return nil
}

type StorefrontConfig struct {
	OrgID            int64
	ThemePreset      string
	Colors           StorefrontColors
	Typography       StorefrontTypography
	Hero             StorefrontHero
	BusinessHours    []BusinessHour
	FulfillmentModes FulfillmentModes
	PaymentMethods   PaymentMethods
	SocialLinks      SocialLinks
	IsPublished      bool
	UpdatedAt        time.Time
}

type StorefrontColors struct {
	Primary string `json:"primary"`
	Accent  string `json:"accent"`
	Bg      string `json:"bg"`
	Surface string `json:"surface"`
	Ink     string `json:"ink"`
}

type StorefrontTypography struct {
	DisplayFont string `json:"display_font"`
	BodyFont    string `json:"body_font"`
}

type StorefrontHero struct {
	Kicker       string `json:"kicker"`
	Headline     string `json:"headline"`
	Subheadline  string `json:"subheadline"`
	BannerKey    string `json:"banner_key,omitempty"`
	DividerStyle string `json:"divider_style"`
}

type BusinessHour struct {
	Weekday   string `json:"weekday"`
	IsOpen    bool   `json:"is_open"`
	OpenTime  string `json:"open_time"`
	CloseTime string `json:"close_time"`
}

type FulfillmentModes struct {
	DeliveryEnabled  bool   `json:"delivery_enabled"`
	PickupEnabled    bool   `json:"pickup_enabled"`
	PickupAddress    string `json:"pickup_address,omitempty"`
	DigitalEnabled   bool   `json:"digital_enabled"`
	ScheduledEnabled bool   `json:"scheduled_enabled"`
}

type TransferAccount struct {
	BankName      string `json:"bank_name"`
	AccountType   string `json:"account_type,omitempty"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
}

type PaymentMethods struct {
	TransferEnabled       bool              `json:"transfer_enabled"`
	TransferRequireProof  bool              `json:"transfer_require_proof"`
	TransferAccounts      []TransferAccount `json:"transfer_accounts"`
	CashEnabled           bool              `json:"cash_enabled"`
	WompiEnabled          bool              `json:"wompi_enabled"`
	WompiPublicKey        string            `json:"wompi_public_key,omitempty"`
	WompiSurchargePercent float64           `json:"wompi_surcharge_percent"`
}

type SocialLinks struct {
	WhatsApp  string `json:"whatsapp,omitempty"`
	Instagram string `json:"instagram,omitempty"`
	Facebook  string `json:"facebook,omitempty"`
	TikTok    string `json:"tiktok,omitempty"`
}

type PublicStorefront struct {
	Organization Organization
	Config       StorefrontConfig
	IsOpenNow    bool
}

// ======================== Defaults ========================

func DefaultStorefrontConfig(orgID int64, orgName, category string) StorefrontConfig {
	hours := make([]BusinessHour, len(enums.WeekdaysOrder))
	for i, wd := range enums.WeekdaysOrder {
		hours[i] = BusinessHour{
			Weekday:   wd,
			IsOpen:    true,
			OpenTime:  "08:00",
			CloseTime: "20:00",
		}
	}

	isDigital := category == enums.CategoryDigitalGoods

	return StorefrontConfig{
		OrgID:       orgID,
		ThemePreset: enums.ThemePresetArtisan,
		Colors: StorefrontColors{
			Primary: enums.DefaultStorePrimaryColor,
			Accent:  enums.DefaultStoreAccentColor,
			Bg:      enums.DefaultStoreBgColor,
			Surface: enums.DefaultStoreSurfaceColor,
			Ink:     enums.DefaultStoreInkColor,
		},
		Typography: StorefrontTypography{
			DisplayFont: enums.DefaultDisplayFont,
			BodyFont:    enums.DefaultBodyFont,
		},
		Hero: StorefrontHero{
			Kicker:       strings.ToUpper(orgName),
			Headline:     "Haz tu pedido en línea",
			Subheadline:  "Paga con transferencia, efectivo o en línea",
			DividerStyle: enums.HeroDividerWave,
		},
		BusinessHours: hours,
		FulfillmentModes: FulfillmentModes{
			DeliveryEnabled:  !isDigital,
			PickupEnabled:    !isDigital,
			DigitalEnabled:   isDigital,
			ScheduledEnabled: false,
		},
		PaymentMethods: PaymentMethods{
			TransferEnabled:       true,
			TransferRequireProof:  true,
			TransferAccounts:      []TransferAccount{},
			CashEnabled:           !isDigital,
			WompiEnabled:          false,
			WompiSurchargePercent: 0,
		},
		SocialLinks: SocialLinks{},
		IsPublished: true,
	}
}

// ======================== Normalization & Validation ========================

func (c *StorefrontConfig) Normalize() {
	c.ThemePreset = strings.ToLower(strings.TrimSpace(c.ThemePreset))
	if c.ThemePreset == "" {
		c.ThemePreset = enums.ThemePresetArtisan
	}

	c.Colors.Primary = strings.ToUpper(strings.TrimSpace(c.Colors.Primary))
	c.Colors.Accent = strings.ToUpper(strings.TrimSpace(c.Colors.Accent))
	c.Colors.Bg = strings.ToUpper(strings.TrimSpace(c.Colors.Bg))
	c.Colors.Surface = strings.ToUpper(strings.TrimSpace(c.Colors.Surface))
	c.Colors.Ink = strings.ToUpper(strings.TrimSpace(c.Colors.Ink))

	c.Typography.DisplayFont = strings.TrimSpace(c.Typography.DisplayFont)
	if c.Typography.DisplayFont == "" {
		c.Typography.DisplayFont = enums.DefaultDisplayFont
	}
	c.Typography.BodyFont = strings.TrimSpace(c.Typography.BodyFont)
	if c.Typography.BodyFont == "" {
		c.Typography.BodyFont = enums.DefaultBodyFont
	}

	if c.Hero.DividerStyle == "" {
		c.Hero.DividerStyle = enums.HeroDividerWave
	}
	c.Hero.Kicker = strings.TrimSpace(c.Hero.Kicker)
	c.Hero.Headline = strings.TrimSpace(c.Hero.Headline)
	c.Hero.Subheadline = strings.TrimSpace(c.Hero.Subheadline)

	if c.PaymentMethods.TransferAccounts == nil {
		c.PaymentMethods.TransferAccounts = []TransferAccount{}
	}
	if c.BusinessHours == nil {
		c.BusinessHours = []BusinessHour{}
	}
}

func (c StorefrontConfig) Validate() error {
	if _, ok := enums.ValidThemePresets[c.ThemePreset]; !ok {
		return ErrInvalidThemePreset
	}

	colors := []string{c.Colors.Primary, c.Colors.Accent, c.Colors.Bg, c.Colors.Surface, c.Colors.Ink}
	for _, col := range colors {
		if !hexColorPattern.MatchString(col) {
			return ErrInvalidHexColor
		}
	}

	if _, ok := enums.ValidHeroDividers[c.Hero.DividerStyle]; !ok {
		return ErrInvalidHeroDivider
	}

	if c.PaymentMethods.WompiSurchargePercent < 0 || c.PaymentMethods.WompiSurchargePercent > enums.MaxWompiSurchargePercent {
		return ErrInvalidPaymentConfig
	}

	return nil
}

// IsOpenAt evaluates whether the store is open at the given moment in its timezone.
func (c StorefrontConfig) IsOpenAt(now time.Time, timezone string) bool {
	if len(c.BusinessHours) == 0 {
		return true
	}

	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc, err = time.LoadLocation(enums.DefaultTimezone)
		if err != nil {
			loc = time.UTC
		}
	}

	local := now.In(loc)
	weekday := strings.ToLower(local.Weekday().String())
	currentHHMM := local.Format("15:04")

	for _, h := range c.BusinessHours {
		if strings.ToLower(h.Weekday) == weekday {
			if !h.IsOpen {
				return false
			}
			return currentHHMM >= h.OpenTime && currentHHMM <= h.CloseTime
		}
	}
	return true
}
