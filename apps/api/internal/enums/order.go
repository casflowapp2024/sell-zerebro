package enums

const (
	OrderSourceStorefront     = "storefront"
	OrderSourceWhatsAppAI     = "whatsapp_ai"
	OrderSourceWhatsAppManual = "whatsapp_manual"
	OrderSourceAdminPOS       = "admin_pos"

	FulfillmentDelivery = "delivery"
	FulfillmentPickup   = "pickup"
	FulfillmentDigital  = "digital"

	OrderStatusPending        = "pending"
	OrderStatusConfirmed      = "confirmed"
	OrderStatusPreparing      = "preparing"
	OrderStatusReady          = "ready"
	OrderStatusOutForDelivery = "out_for_delivery"
	OrderStatusCompleted      = "completed"
	OrderStatusCancelled      = "cancelled"

	PaymentMethodTransfer = "transfer"
	PaymentMethodCash     = "cash"
	PaymentMethodWompi    = "wompi"

	PaymentStatusUnpaid              = "unpaid"
	PaymentStatusPendingVerification = "pending_verification"
	PaymentStatusPaid                = "paid"
	PaymentStatusRejected            = "rejected"
	PaymentStatusRefunded            = "refunded"

	OrderCodePrefix = "ZRB-"
	OrderCodeBytes  = 4
)

var ValidFulfillmentTypes = map[string]struct{}{
	FulfillmentDelivery: {},
	FulfillmentPickup:   {},
	FulfillmentDigital:  {},
}

var ValidPaymentMethods = map[string]struct{}{
	PaymentMethodTransfer: {},
	PaymentMethodCash:     {},
	PaymentMethodWompi:    {},
}

var ValidOrderStatuses = map[string]struct{}{
	OrderStatusPending:        {},
	OrderStatusConfirmed:      {},
	OrderStatusPreparing:      {},
	OrderStatusReady:          {},
	OrderStatusOutForDelivery: {},
	OrderStatusCompleted:      {},
	OrderStatusCancelled:      {},
}

var ValidPaymentStatuses = map[string]struct{}{
	PaymentStatusUnpaid:              {},
	PaymentStatusPendingVerification: {},
	PaymentStatusPaid:                {},
	PaymentStatusRejected:            {},
	PaymentStatusRefunded:            {},
}
