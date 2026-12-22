package mappers

import (
	"errors"
	"net/http"

	"zerebro/internal/core/domain"
)

var errorStatusMap = map[error]int{
	domain.ErrUnauthorized:                http.StatusUnauthorized,
	domain.ErrInvalidCredentials:          http.StatusUnauthorized,
	domain.ErrInvalidSession:              http.StatusUnauthorized,
	domain.ErrForbidden:                   http.StatusForbidden,
	domain.ErrNotOrgMember:                http.StatusForbidden,
	domain.ErrOrgAdminRequired:            http.StatusForbidden,
	domain.ErrNotFound:                    http.StatusNotFound,
	domain.ErrOrgNotFound:                 http.StatusNotFound,
	domain.ErrStorefrontNotFound:          http.StatusNotFound,
	domain.ErrStorefrontUnpublished:       http.StatusNotFound,
	domain.ErrCustomDomainNotFound:        http.StatusNotFound,
	domain.ErrConflict:                    http.StatusConflict,
	domain.ErrTooManyRequests:             http.StatusTooManyRequests,
	domain.ErrEmailAlreadyExists:          http.StatusConflict,
	domain.ErrOrgSlugTaken:                http.StatusConflict,
	domain.ErrBadInput:                    http.StatusBadRequest,
	domain.ErrWeakPassword:                http.StatusBadRequest,
	domain.ErrInvalidEmail:                http.StatusBadRequest,
	domain.ErrFullNameRequired:            http.StatusBadRequest,
	domain.ErrOrgNameRequired:             http.StatusBadRequest,
	domain.ErrOrgSlugInvalid:              http.StatusBadRequest,
	domain.ErrOrgSlugReserved:             http.StatusBadRequest,
	domain.ErrInvalidCategory:             http.StatusBadRequest,
	domain.ErrInvalidThemePreset:          http.StatusBadRequest,
	domain.ErrInvalidHexColor:             http.StatusBadRequest,
	domain.ErrInvalidHeroDivider:          http.StatusBadRequest,
	domain.ErrInvalidPaymentConfig:        http.StatusBadRequest,
	domain.ErrCategoryNotFound:            http.StatusNotFound,
	domain.ErrCategoryNameRequired:        http.StatusBadRequest,
	domain.ErrProductNotFound:             http.StatusNotFound,
	domain.ErrProductNameRequired:         http.StatusBadRequest,
	domain.ErrProductSlugTaken:            http.StatusConflict,
	domain.ErrInvalidProductType:          http.StatusBadRequest,
	domain.ErrProductVariantsEmpty:        http.StatusBadRequest,
	domain.ErrInvalidVariantPrice:         http.StatusBadRequest,
	domain.ErrDuplicateSKU:                http.StatusConflict,
	domain.ErrInvalidPromotion:            http.StatusBadRequest,
	domain.ErrInvalidModifierGroup:        http.StatusBadRequest,
	domain.ErrInvalidModifierSelection:    http.StatusBadRequest,
	domain.ErrModifierGroupRequired:       http.StatusBadRequest,
	domain.ErrModifierSelectionOutOfRange: http.StatusBadRequest,
	domain.ErrImageRequired:               http.StatusBadRequest,
	domain.ErrInvalidImageType:            http.StatusBadRequest,
	domain.ErrImageTooLarge:               http.StatusBadRequest,
	domain.ErrLogoImageTooLarge:           http.StatusBadRequest,
	domain.ErrBannerImageTooLarge:         http.StatusBadRequest,
	domain.ErrDeliveryZoneNotFound:        http.StatusNotFound,
	domain.ErrDeliveryZoneNameEmpty:       http.StatusBadRequest,
	domain.ErrInvalidDeliveryCost:         http.StatusBadRequest,
	domain.ErrProductUnavailable:          http.StatusConflict,
	domain.ErrVariantUnavailable:          http.StatusConflict,
	domain.ErrInvalidBusinessHours:        http.StatusBadRequest,
	domain.ErrInvalidLayout:               http.StatusBadRequest,
	domain.ErrInvalidSheetURL:             http.StatusBadRequest,
	domain.ErrSheetNotAccessible:          http.StatusBadRequest,
	domain.ErrSheetTooLarge:               http.StatusBadRequest,
	domain.ErrSheetLinkNotFound:           http.StatusNotFound,
	domain.ErrOrderNotFound:               http.StatusNotFound,
	domain.ErrOrderItemsEmpty:             http.StatusBadRequest,
	domain.ErrInvalidFulfillmentType:      http.StatusBadRequest,
	domain.ErrInvalidPaymentMethod:        http.StatusBadRequest,
	domain.ErrInvalidOrderStatus:          http.StatusBadRequest,
	domain.ErrInvalidPaymentStatus:        http.StatusBadRequest,
	domain.ErrDeliveryAddressRequired:     http.StatusBadRequest,
	domain.ErrDeliveryZoneMinOrder:        http.StatusBadRequest,
	domain.ErrTransferProofRequired:       http.StatusBadRequest,
	domain.ErrVariantNotFound:             http.StatusBadRequest,
	domain.ErrInsufficientStock:           http.StatusConflict,
	domain.ErrCustomerInfoRequired:        http.StatusBadRequest,
	domain.ErrStoreClosed:                 http.StatusConflict,
	domain.ErrSchedulingDisabled:          http.StatusBadRequest,
	domain.ErrScheduleInPast:              http.StatusBadRequest,
	domain.ErrScheduleOutsideHours:        http.StatusBadRequest,
	domain.ErrCouponNotFound:              http.StatusNotFound,
	domain.ErrCouponCodeRequired:          http.StatusBadRequest,
	domain.ErrInvalidCoupon:               http.StatusBadRequest,
	domain.ErrCouponInactive:              http.StatusBadRequest,
	domain.ErrCouponNotStarted:            http.StatusBadRequest,
	domain.ErrCouponExpired:               http.StatusBadRequest,
	domain.ErrCouponExhausted:             http.StatusConflict,
	domain.ErrCouponCustomerLimit:         http.StatusConflict,
	domain.ErrCouponMinOrder:              http.StatusBadRequest,
	domain.ErrWhatsAppNotConfigured:       http.StatusNotFound,
	domain.ErrInvalidWAMode:               http.StatusBadRequest,
	domain.ErrInvalidWARule:               http.StatusBadRequest,
	domain.ErrConversationNotFound:        http.StatusNotFound,
	domain.ErrWebhookVerifyFailed:         http.StatusForbidden,
	domain.ErrStorageNotConfigured:        http.StatusServiceUnavailable,
}

// HTTPStatusForError resolves a domain sentinel error to its HTTP status code.
func HTTPStatusForError(err error) int {
	for target, status := range errorStatusMap {
		if errors.Is(err, target) {
			return status
		}
	}
	return http.StatusInternalServerError
}
