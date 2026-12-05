package enums

const (
	RoleOwner = "owner"
	RoleAdmin = "admin"
	RoleStaff = "staff"

	CategoryRestaurant   = "restaurant"
	CategoryBakery       = "bakery"
	CategoryRetail       = "retail"
	CategoryDigitalGoods = "digital_goods"

	DefaultCurrency = "COP"
	DefaultTimezone = "America/Bogota"

	MinSlugLength = 3
	MaxSlugLength = 63

	ThemePresetArtisan   = "artisan"
	ThemePresetModern    = "modern"
	ThemePresetEditorial = "editorial"
	ThemePresetMinimal   = "minimal"

	HeroDividerWave = "wave"
	HeroDividerNone = "none"

	DomainStatusPendingDNS = "pending_dns"
	DomainStatusVerifying  = "verifying"
	DomainStatusActive     = "active"
	DomainStatusFailed     = "failed"

	DefaultStorePrimaryColor = "#A98259"
	DefaultStoreAccentColor  = "#6B1510"
	DefaultStoreBgColor      = "#FFFFFF"
	DefaultStoreSurfaceColor = "#FAF7F2"
	DefaultStoreInkColor     = "#2E1A12"

	DefaultDisplayFont = "Fredoka"
	DefaultBodyFont    = "Figtree"

	MaxWompiSurchargePercent = 25.0
)

var ValidBusinessCategories = map[string]struct{}{
	CategoryRestaurant:   {},
	CategoryBakery:       {},
	CategoryRetail:       {},
	CategoryDigitalGoods: {},
}

var ValidOrgRoles = map[string]struct{}{
	RoleOwner: {},
	RoleAdmin: {},
	RoleStaff: {},
}

var ValidThemePresets = map[string]struct{}{
	ThemePresetArtisan:   {},
	ThemePresetModern:    {},
	ThemePresetEditorial: {},
	ThemePresetMinimal:   {},
}

var ValidHeroDividers = map[string]struct{}{
	HeroDividerWave: {},
	HeroDividerNone: {},
}

var ReservedSlugs = map[string]struct{}{
	"www":       {},
	"app":       {},
	"api":       {},
	"cdn":       {},
	"shops":     {},
	"store":     {},
	"stores":    {},
	"admin":     {},
	"auth":      {},
	"login":     {},
	"register":  {},
	"dashboard": {},
	"zerebro":   {},
	"support":   {},
	"docs":      {},
	"mail":      {},
	"static":    {},
}

var WeekdaysOrder = []string{
	"monday",
	"tuesday",
	"wednesday",
	"thursday",
	"friday",
	"saturday",
	"sunday",
}
