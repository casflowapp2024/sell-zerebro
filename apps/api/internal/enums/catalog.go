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
)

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
