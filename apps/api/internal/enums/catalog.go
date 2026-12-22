package enums

const (
	ProductTypePhysical = "physical"
	ProductTypeDigital  = "digital"

	PromoDiscountPercentage = "percentage"
	PromoDiscountFixed      = "fixed"

	PromoSchedulePermanent = "permanent"
	PromoScheduleScheduled = "scheduled"

	DefaultVariantLabel      = "Estándar"
	DefaultLowStockThreshold = 5
	MaxPromoPercentage       = 100.0
	PresignedURLExpiryHours  = 6
	MaxProductImageBytes     = 5 * 1024 * 1024
	ProductImageTokenBytes   = 16
	ProductImageKeyPrefix    = "orgs"
	ProductImageSubdir       = "products"
	FormFieldProductImage    = "file"

	StockReasonManualAdjustment = "manual_adjustment"
	StockReasonInitial          = "initial"
	StockReasonOrderPlaced      = "order_placed"
	StockReasonOrderCancelled   = "order_cancelled"

	SheetLinkEntityProducts   = "products"
	SheetLinkEntityCategories = "categories"
	SheetLinkEntityZones      = "zones"

	GoogleSheetsHost = "docs.google.com"
	// Google's CSV export responds with a redirect to a dynamically-named
	// googleusercontent.com subdomain that actually serves the file (e.g.
	// doc-08-4o-sheets.googleusercontent.com) — confirmed against a real public
	// sheet, not a guess. The redirect target is chosen by Google's own server, not
	// by the sheet ID a user supplies, so allowing this specific suffix does not
	// reopen the SSRF the docs.google.com-only whitelist closes.
	GoogleUserContentHostSuffix = ".googleusercontent.com"
	MaxSheetCSVBytes            = 5 * 1024 * 1024
	SheetFetchTimeoutMS         = 10000
)

var ValidSheetLinkEntities = map[string]struct{}{
	SheetLinkEntityProducts:   {},
	SheetLinkEntityCategories: {},
	SheetLinkEntityZones:      {},
}

var AllowedProductImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

var ValidProductTypes = map[string]struct{}{
	ProductTypePhysical: {},
	ProductTypeDigital:  {},
}

var ValidPromoDiscountTypes = map[string]struct{}{
	PromoDiscountPercentage: {},
	PromoDiscountFixed:      {},
}

var ValidPromoScheduleTypes = map[string]struct{}{
	PromoSchedulePermanent: {},
	PromoScheduleScheduled: {},
}

var BarrioStopwords = map[string]struct{}{
	"barrio":       {},
	"sector":       {},
	"conjunto":     {},
	"urbanizacion": {},
	"etapa":        {},
	"el":           {},
	"la":           {},
	"los":          {},
	"las":          {},
	"de":           {},
	"del":          {},
}
