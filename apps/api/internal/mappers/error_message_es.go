package mappers

import (
	"errors"

	"zerebro/internal/core/domain"
)

// genericUserMessageES is shown for any domain error without an explicit Spanish
// translation below. It never leaks the English sentinel text to the end user.
const genericUserMessageES = "No pudimos procesar tu solicitud. Intenta de nuevo."

// userMessageES maps domain sentinel errors to the Spanish message a customer or
// merchant should see. internal/core/domain/errors.go stays in English for logs and
// tests; this map translates only what actually reaches a person.
var userMessageES = map[error]string{
	// Auth & session
	domain.ErrUnauthorized:       "No tienes una sesión activa. Inicia sesión de nuevo.",
	domain.ErrForbidden:          "No tienes permiso para realizar esta acción.",
	domain.ErrInvalidCredentials: "Correo o contraseña incorrectos.",
	domain.ErrEmailAlreadyExists: "Ya existe una cuenta con este correo electrónico.",
	domain.ErrWeakPassword:       "La contraseña debe tener entre 8 y 128 caracteres.",
	domain.ErrInvalidSession:     "Tu sesión ha expirado. Inicia sesión de nuevo.",
	domain.ErrInvalidEmail:       "El correo electrónico no es válido.",
	domain.ErrFullNameRequired:   "El nombre completo es obligatorio.",

	// Organization
	domain.ErrOrgNotFound:      "No encontramos este negocio.",
	domain.ErrOrgNameRequired:  "El nombre del negocio es obligatorio.",
	domain.ErrOrgSlugInvalid:   "El enlace de tu tienda debe tener entre 3 y 63 letras minúsculas, números o guiones.",
	domain.ErrOrgSlugReserved:  "Ese enlace de tienda está reservado. Elige otro.",
	domain.ErrOrgSlugTaken:     "Ese enlace de tienda ya está en uso. Elige otro.",
	domain.ErrInvalidCategory:  "La categoría del negocio no es válida.",
	domain.ErrNotOrgMember:     "No perteneces a este negocio.",
	domain.ErrOrgAdminRequired: "Necesitas permisos de administrador para hacer esto.",

	// Storefront
	domain.ErrStorefrontNotFound:    "No encontramos la configuración de esta tienda.",
	domain.ErrStorefrontUnpublished: "Esta tienda no está disponible en este momento.",
	domain.ErrInvalidThemePreset:    "El estilo de tienda elegido no es válido.",
	domain.ErrInvalidHexColor:       "Los colores deben ser valores hexadecimales válidos, como #A98259.",
	domain.ErrInvalidHeroDivider:    "El estilo de divisor de portada no es válido.",
	domain.ErrInvalidPaymentConfig:  "La configuración de métodos de pago no es válida.",
	domain.ErrCustomDomainNotFound:  "No encontramos ese dominio personalizado.",
	domain.ErrInvalidBusinessHours:  "Revisa los horarios de atención: alguna hora no es válida.",
	domain.ErrInvalidLayout:         "La configuración de las secciones de tu tienda no es válida.",
	domain.ErrInvalidSheetURL:       "Ese enlace no parece una hoja de Google. Copia la URL desde la barra de direcciones.",
	domain.ErrSheetNotAccessible:    "No pudimos leer la hoja. Compártela como \"Cualquier persona con el enlace\" y vuelve a intentar.",
	domain.ErrSheetTooLarge:         "La hoja es demasiado grande para importarla.",
	domain.ErrSheetLinkNotFound:     "No hay una hoja enlazada para esta entidad.",

	// Catalog & delivery
	domain.ErrCategoryNotFound:            "No encontramos esa categoría.",
	domain.ErrCategoryNameRequired:        "El nombre de la categoría es obligatorio.",
	domain.ErrProductNotFound:             "No encontramos ese producto.",
	domain.ErrProductNameRequired:         "El nombre del producto es obligatorio.",
	domain.ErrProductSlugTaken:            "Ya existe un producto con ese nombre.",
	domain.ErrInvalidProductType:          "El tipo de producto no es válido.",
	domain.ErrProductVariantsEmpty:        "El producto debe tener al menos una variante.",
	domain.ErrInvalidVariantPrice:         "El precio de la variante debe ser cero o mayor.",
	domain.ErrDuplicateSKU:                "Ya existe una variante con ese SKU.",
	domain.ErrInvalidPromotion:            "La configuración de la promoción no es válida.",
	domain.ErrInvalidModifierGroup:        "La configuración del grupo de adiciones no es válida.",
	domain.ErrInvalidModifierSelection:    "Una de las adiciones elegidas ya no está disponible.",
	domain.ErrModifierGroupRequired:       "Debes elegir una opción en un grupo obligatorio de adiciones.",
	domain.ErrModifierSelectionOutOfRange: "Elegiste más o menos opciones de las permitidas en un grupo de adiciones.",
	domain.ErrImageRequired:               "Debes seleccionar una imagen.",
	domain.ErrInvalidImageType:            "La imagen debe ser JPG, PNG, WebP o GIF.",
	domain.ErrImageTooLarge:               "La imagen no puede superar los 5 MB.",
	domain.ErrLogoImageTooLarge:           "El logo no puede superar los 2 MB.",
	domain.ErrBannerImageTooLarge:         "La portada no puede superar los 8 MB.",
	domain.ErrDeliveryZoneNotFound:        "No encontramos esa zona de domicilio.",
	domain.ErrDeliveryZoneNameEmpty:       "El nombre de la zona de domicilio es obligatorio.",
	domain.ErrInvalidDeliveryCost:         "El costo de domicilio debe ser cero o mayor.",
	domain.ErrProductUnavailable:          "Este producto ya no está disponible.",
	domain.ErrVariantUnavailable:          "La opción que elegiste ya no está disponible.",
	domain.ErrStorageNotConfigured:        "El almacenamiento de archivos no está disponible en este momento.",

	// Orders
	domain.ErrOrderNotFound:           "No encontramos ese pedido.",
	domain.ErrOrderItemsEmpty:         "Tu pedido debe tener al menos un producto.",
	domain.ErrInvalidFulfillmentType:  "El modo de entrega elegido no es válido.",
	domain.ErrInvalidPaymentMethod:    "El método de pago elegido no es válido.",
	domain.ErrInvalidOrderStatus:      "El estado del pedido no es válido.",
	domain.ErrInvalidPaymentStatus:    "El estado del pago no es válido.",
	domain.ErrDeliveryAddressRequired: "Necesitamos tu dirección y barrio para el domicilio.",
	domain.ErrDeliveryZoneMinOrder:    "Tu pedido no alcanza el mínimo para domicilio en este barrio.",
	domain.ErrTransferProofRequired:   "Necesitamos el comprobante de pago para confirmar tu pedido.",
	domain.ErrVariantNotFound:         "La opción que elegiste ya no está disponible.",
	domain.ErrInsufficientStock:       "Ya no tenemos suficientes unidades de este producto.",
	domain.ErrCustomerInfoRequired:    "Necesitamos tu nombre y celular para confirmar el pedido.",
	domain.ErrStoreClosed:             "La tienda está cerrada en este momento. Programa tu pedido para cuando abramos.",
	domain.ErrSchedulingDisabled:      "Esta tienda no acepta pedidos programados.",
	domain.ErrScheduleInPast:          "La fecha que elegiste ya pasó. Elige una hora futura.",
	domain.ErrScheduleOutsideHours:    "Elige una hora dentro del horario de atención de la tienda.",

	// Coupons
	domain.ErrCouponNotFound:      "Ese cupón no existe.",
	domain.ErrCouponCodeRequired:  "Escribe un código de cupón.",
	domain.ErrInvalidCoupon:       "La configuración del cupón no es válida.",
	domain.ErrCouponInactive:      "Ese cupón ya no está activo.",
	domain.ErrCouponNotStarted:    "Ese cupón todavía no está disponible.",
	domain.ErrCouponExpired:       "Ese cupón ya expiró.",
	domain.ErrCouponExhausted:     "Ese cupón ya alcanzó su límite de usos.",
	domain.ErrCouponCustomerLimit: "Ya usaste este cupón el máximo de veces permitido.",
	domain.ErrCouponMinOrder:      "Tu pedido no alcanza el mínimo para usar este cupón.",

	// WhatsApp
	domain.ErrWhatsAppNotConfigured: "El canal de WhatsApp no está configurado para este negocio.",
	domain.ErrInvalidWAMode:         "El modo de automatización de WhatsApp no es válido.",
	domain.ErrInvalidWARule:         "La regla automática de WhatsApp no es válida.",
	domain.ErrConversationNotFound:  "No encontramos esa conversación.",
	domain.ErrWebhookVerifyFailed:   "No pudimos verificar el webhook de WhatsApp.",

	// Generic
	domain.ErrNotFound:        "No encontramos lo que buscas.",
	domain.ErrConflict:        "Esta acción entra en conflicto con el estado actual.",
	domain.ErrTooManyRequests: "Has intentado demasiadas veces. Espera unos minutos e inténtalo de nuevo.",
	domain.ErrBadInput:        "Revisa la información enviada e intenta de nuevo.",
}

// UserMessageForError resolves a domain sentinel error to the Spanish message a
// customer or merchant should see, falling back to a safe generic message for any
// error without an explicit translation (including infrastructure errors, which are
// never meant to reach a user in the first place).
func UserMessageForError(err error) string {
	for target, message := range userMessageES {
		if errors.Is(err, target) {
			return message
		}
	}
	return genericUserMessageES
}
