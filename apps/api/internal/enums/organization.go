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

	LayoutSectionHero       = "hero"
	LayoutSectionSearch     = "search"
	LayoutSectionFeatured   = "featured"
	LayoutSectionCategories = "categories"
	LayoutSectionCatalog    = "catalog"
	LayoutSectionHours      = "hours"
	LayoutSectionSocial     = "social"

	LayoutSizeCompact = "compact"
	LayoutSizeNormal  = "normal"
	LayoutSizeLarge   = "large"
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

// DefaultLayoutOrder is the exact order the storefront renders today. It is the single
// source of truth for which section IDs exist, their default order, and — paired with
// LayoutSectionAllowedSizes — which sizes each one supports. domain.Normalize appends
// any ID here missing from a saved layout, so a newly introduced section (e.g. a future
// "promos") rolls out to existing stores automatically, with no migration needed.
var DefaultLayoutOrder = []string{
	LayoutSectionHero,
	LayoutSectionSearch,
	LayoutSectionFeatured,
	LayoutSectionCategories,
	LayoutSectionCatalog,
	LayoutSectionHours,
	LayoutSectionSocial,
}

var ValidLayoutSectionIDs = map[string]struct{}{
	LayoutSectionHero:       {},
	LayoutSectionSearch:     {},
	LayoutSectionFeatured:   {},
	LayoutSectionCategories: {},
	LayoutSectionCatalog:    {},
	LayoutSectionHours:      {},
	LayoutSectionSocial:     {},
}

var ValidLayoutSizes = map[string]struct{}{
	LayoutSizeCompact: {},
	LayoutSizeNormal:  {},
	LayoutSizeLarge:   {},
}

// LayoutSectionAllowedSizes lists, per section, which sizes it accepts. A section
// absent here (none currently) would be treated as "normal only" by Validate.
var LayoutSectionAllowedSizes = map[string]map[string]struct{}{
	LayoutSectionHero:       {LayoutSizeCompact: {}, LayoutSizeNormal: {}, LayoutSizeLarge: {}},
	LayoutSectionSearch:     {LayoutSizeNormal: {}},
	LayoutSectionFeatured:   {LayoutSizeCompact: {}, LayoutSizeNormal: {}, LayoutSizeLarge: {}},
	LayoutSectionCategories: {LayoutSizeNormal: {}},
	LayoutSectionCatalog:    {LayoutSizeCompact: {}, LayoutSizeNormal: {}, LayoutSizeLarge: {}},
	LayoutSectionHours:      {LayoutSizeNormal: {}},
	LayoutSectionSocial:     {LayoutSizeNormal: {}},
}

// NonHideableLayoutSections cannot be turned off: a store with no catalog is not a store.
var NonHideableLayoutSections = map[string]struct{}{
	LayoutSectionCatalog: {},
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
