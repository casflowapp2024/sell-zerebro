package domain

import "errors"

var (
	// Infrastructure / system errors
	ErrInitializingDb        = errors.New("failed to initialize database")
	ErrPingDb                = errors.New("failed to ping database")
	ErrMigration             = errors.New("failed to run database migrations")
	ErrInitializingDriver    = errors.New("failed to initialize migration driver")
	ErrInstantiatingMigrator = errors.New("failed to instantiate migrator")
	ErrBeginTrx              = errors.New("failed to begin transaction")
	ErrStorageNotConfigured  = errors.New("object storage is not configured")
	ErrInternal              = errors.New("internal server error")

	// Auth & session errors
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrEmailAlreadyExists  = errors.New("an account with this email already exists")
	ErrWeakPassword        = errors.New("password must be between 8 and 128 characters")
	ErrInvalidSession      = errors.New("session is invalid or expired")
	ErrInvalidEmail        = errors.New("invalid email address")
	ErrFullNameRequired    = errors.New("full name is required")

	// Organization errors
	ErrOrgNotFound         = errors.New("organization not found")
	ErrOrgNameRequired     = errors.New("organization name is required")
	ErrOrgSlugInvalid      = errors.New("slug must be 3-63 lowercase letters, numbers, or hyphens")
	ErrOrgSlugReserved     = errors.New("this store slug is reserved")
	ErrOrgSlugTaken        = errors.New("this store slug is already taken")
	ErrInvalidCategory     = errors.New("invalid business category")
	ErrNotOrgMember        = errors.New("user is not a member of this organization")
	ErrOrgAdminRequired    = errors.New("organization admin role is required")

	// Storefront errors
	ErrStorefrontNotFound    = errors.New("storefront not found")
	ErrStorefrontUnpublished = errors.New("storefront is not currently published")
	ErrInvalidThemePreset    = errors.New("invalid storefront theme preset")
	ErrInvalidHexColor       = errors.New("colors must be valid 6-digit hex values like #A98259")
	ErrInvalidHeroDivider    = errors.New("invalid hero divider style")
	ErrInvalidPaymentConfig  = errors.New("invalid payment configuration")
	ErrCustomDomainNotFound  = errors.New("custom domain not found")

	// Catalog & delivery errors
	ErrCategoryNotFound      = errors.New("category not found")
	ErrCategoryNameRequired  = errors.New("category name is required")
	ErrProductNotFound       = errors.New("product not found")
	ErrProductNameRequired   = errors.New("product name is required")
	ErrProductSlugTaken      = errors.New("a product with this slug already exists")
	ErrInvalidProductType    = errors.New("invalid product type")
	ErrProductVariantsEmpty  = errors.New("product must have at least one variant")
	ErrInvalidVariantPrice   = errors.New("variant price must be zero or greater")
	ErrDuplicateSKU          = errors.New("a variant with this SKU already exists")
	ErrInvalidPromotion      = errors.New("invalid product promotion configuration")
	ErrInvalidModifierGroup  = errors.New("invalid modifier group configuration")
	ErrImageRequired         = errors.New("product image file is required")
	ErrInvalidImageType      = errors.New("product image must be a JPG, PNG, WebP, or GIF")
	ErrImageTooLarge         = errors.New("product image must be 5 MB or smaller")
	ErrDeliveryZoneNotFound  = errors.New("delivery zone not found")
	ErrDeliveryZoneNameEmpty = errors.New("delivery zone name is required")
	ErrInvalidDeliveryCost   = errors.New("delivery cost must be zero or greater")

	// Order errors
	ErrOrderNotFound            = errors.New("order not found")
	ErrOrderItemsEmpty          = errors.New("order must contain at least one item")
	ErrInvalidFulfillmentType   = errors.New("invalid fulfillment type")
	ErrInvalidPaymentMethod     = errors.New("invalid payment method")
	ErrInvalidOrderStatus       = errors.New("invalid order status")
	ErrInvalidPaymentStatus     = errors.New("invalid payment status")
	ErrDeliveryAddressRequired  = errors.New("delivery address and zone are required for delivery orders")
	ErrDeliveryZoneMinOrder     = errors.New("order subtotal does not meet the delivery zone minimum")
	ErrTransferProofRequired    = errors.New("payment proof is required for transfer orders")
	ErrVariantNotFound          = errors.New("selected product variant not found")
	ErrInsufficientStock        = errors.New("insufficient stock for selected product variant")
	ErrCustomerInfoRequired     = errors.New("customer name and phone are required")

	// WhatsApp errors
	ErrWhatsAppNotConfigured = errors.New("whatsapp channel is not configured for this organization")
	ErrInvalidWAMode         = errors.New("invalid whatsapp automation mode")
	ErrInvalidWARule         = errors.New("invalid whatsapp automation rule")
	ErrConversationNotFound  = errors.New("conversation not found")
	ErrWebhookVerifyFailed   = errors.New("whatsapp webhook verification failed")

	// Generic domain errors
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource conflict")
	ErrBadInput = errors.New("invalid input")
)
