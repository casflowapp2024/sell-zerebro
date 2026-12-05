package domain

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"strings"
	"time"

	"zerebro/internal/enums"
)

type Customer struct {
	ID        int64
	OrgID     int64
	FullName  string
	Phone     string
	Email     *string
	Notes     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type SelectedModifier struct {
	ModifierID int64   `json:"modifier_id,omitempty"`
	GroupName  string  `json:"group_name,omitempty"`
	Name       string  `json:"name"`
	PriceDelta float64 `json:"price_delta"`
}

type OrderItemInput struct {
	ProductID         int64              `json:"product_id" binding:"required,min=1"`
	VariantID         int64              `json:"variant_id" binding:"required,min=1"`
	Quantity          int                `json:"quantity" binding:"required,min=1"`
	SelectedModifiers []SelectedModifier `json:"selected_modifiers,omitempty"`
	Notes             *string            `json:"notes,omitempty"`
}

type OrderItem struct {
	ID                int64              `json:"id,omitempty"`
	OrderID           int64              `json:"order_id,omitempty"`
	OrgID             int64              `json:"org_id,omitempty"`
	ProductID         *int64             `json:"product_id,omitempty"`
	VariantID         *int64             `json:"variant_id,omitempty"`
	ProductName       string             `json:"product_name"`
	VariantLabel      string             `json:"variant_label"`
	UnitPrice         float64            `json:"unit_price"`
	Quantity          int                `json:"quantity"`
	Subtotal          float64            `json:"subtotal"`
	SelectedModifiers []SelectedModifier `json:"selected_modifiers"`
	Notes             *string            `json:"notes,omitempty"`
}

type Order struct {
	ID               int64
	OrgID            int64
	CustomerID       int64
	PublicCode       string
	Source           string
	FulfillmentType  string
	DeliveryZoneID   *int64
	DeliveryZoneName *string
	DeliveryAddress  *string
	DeliveryDetails  *string
	ScheduledFor     *time.Time
	Subtotal         float64
	DeliveryCost     float64
	PaymentFee       float64
	Discount         float64
	Total            float64
	Status           string
	PaymentMethod    string
	PaymentStatus    string
	PaymentProofKey  *string
	GatewayReference *string
	Notes            *string
	CreatedAt        time.Time
	UpdatedAt        time.Time

	// Hydrated fields
	CustomerName  string
	CustomerPhone string
	CustomerEmail *string
	Items         []OrderItem
}

type Orders []Order

type CreateOrderInput struct {
	Source          string
	CustomerName    string
	CustomerPhone   string
	CustomerEmail   *string
	FulfillmentType string
	DeliveryZoneID  *int64
	DeliveryAddress *string
	DeliveryDetails *string
	ScheduledFor    *time.Time
	PaymentMethod   string
	PaymentProofKey *string
	Notes           *string
	Items           []OrderItemInput
}

type OrderQuote struct {
	Items            []OrderItem `json:"items"`
	Subtotal         float64     `json:"subtotal"`
	DeliveryCost     float64     `json:"delivery_cost"`
	PaymentFee       float64     `json:"payment_fee"`
	SurchargePercent float64     `json:"surcharge_percent"`
	Total            float64     `json:"total"`
	MeetsZoneMinimum bool        `json:"meets_zone_minimum"`
	MissingForMin    float64     `json:"missing_for_min"`
}

// ======================== Pricing & Building ========================

func GenerateOrderCode() string {
	buf := make([]byte, enums.OrderCodeBytes)
	_, _ = rand.Read(buf)
	return enums.OrderCodePrefix + strings.ToUpper(hex.EncodeToString(buf))
}

func (in *CreateOrderInput) Normalize() {
	in.CustomerName = strings.TrimSpace(in.CustomerName)
	in.CustomerPhone = strings.TrimSpace(in.CustomerPhone)
	in.FulfillmentType = strings.ToLower(strings.TrimSpace(in.FulfillmentType))
	in.PaymentMethod = strings.ToLower(strings.TrimSpace(in.PaymentMethod))
	if in.Source == "" {
		in.Source = enums.OrderSourceStorefront
	}
	if in.DeliveryAddress != nil {
		t := strings.TrimSpace(*in.DeliveryAddress)
		if t == "" {
			in.DeliveryAddress = nil
		} else {
			in.DeliveryAddress = &t
		}
	}
}

// BuildOrderQuote prices every item against authoritative catalog data, applies active
// promotions, delivery zone rules, and optional Wompi surcharge.
func BuildOrderQuote(
	input CreateOrderInput,
	catalog Products,
	zone *DeliveryZone,
	sf StorefrontConfig,
	timezone string,
	now time.Time,
) (*OrderQuote, error) {
	if len(input.Items) == 0 {
		return nil, ErrOrderItemsEmpty
	}
	if _, ok := enums.ValidFulfillmentTypes[input.FulfillmentType]; !ok {
		return nil, ErrInvalidFulfillmentType
	}
	if _, ok := enums.ValidPaymentMethods[input.PaymentMethod]; !ok {
		return nil, ErrInvalidPaymentMethod
	}

	prodByID := make(map[int64]Product, len(catalog))
	for _, p := range catalog {
		prodByID[p.ID] = p
	}

	items := make([]OrderItem, 0, len(input.Items))
	subtotal := 0.0

	for _, line := range input.Items {
		prod, ok := prodByID[line.ProductID]
		if !ok {
			return nil, ErrVariantNotFound
		}

		var matchedVariant *ProductVariant
		for i := range prod.Variants {
			if prod.Variants[i].ID == line.VariantID {
				matchedVariant = &prod.Variants[i]
				break
			}
		}
		if matchedVariant == nil {
			return nil, ErrVariantNotFound
		}
		if matchedVariant.Stock.TrackInventory && matchedVariant.Stock.Available() < line.Quantity {
			return nil, ErrInsufficientStock
		}

		baseUnit := prod.Promotion.ApplyTo(matchedVariant.Price, now, timezone)
		modDelta := 0.0
		mods := line.SelectedModifiers
		if mods == nil {
			mods = []SelectedModifier{}
		}
		for _, m := range mods {
			modDelta += m.PriceDelta
		}

		unitPrice := roundMoney(baseUnit + modDelta)
		lineSub := roundMoney(unitPrice * float64(line.Quantity))
		subtotal = roundMoney(subtotal + lineSub)

		pid := prod.ID
		vid := matchedVariant.ID
		items = append(items, OrderItem{
			ProductID:         &pid,
			VariantID:         &vid,
			ProductName:       prod.Name,
			VariantLabel:      matchedVariant.Label,
			UnitPrice:         unitPrice,
			Quantity:          line.Quantity,
			Subtotal:          lineSub,
			SelectedModifiers: mods,
			Notes:             line.Notes,
		})
	}

	deliveryCost := 0.0
	meetsMin := true
	missingMin := 0.0
	if input.FulfillmentType == enums.FulfillmentDelivery && zone != nil {
		deliveryCost = zone.ShippingCostFor(subtotal)
		if zone.MinOrderAmount != nil && subtotal < *zone.MinOrderAmount {
			meetsMin = false
			missingMin = roundMoney(*zone.MinOrderAmount - subtotal)
		}
	}

	preFeeTotal := roundMoney(subtotal + deliveryCost)
	surchargePct := 0.0
	paymentFee := 0.0
	if input.PaymentMethod == enums.PaymentMethodWompi && sf.PaymentMethods.WompiSurchargePercent > 0 {
		surchargePct = sf.PaymentMethods.WompiSurchargePercent
		paymentFee = roundMoney(preFeeTotal * (surchargePct / 100.0))
	}

	total := roundMoney(preFeeTotal + paymentFee)
	return &OrderQuote{
		Items:            items,
		Subtotal:         subtotal,
		DeliveryCost:     deliveryCost,
		PaymentFee:       paymentFee,
		SurchargePercent: surchargePct,
		Total:            total,
		MeetsZoneMinimum: meetsMin,
		MissingForMin:    missingMin,
	}, nil
}

// ValidateForCreation enforces checkout invariants before persisting an order.
func ValidateOrderForCreation(input CreateOrderInput, quote *OrderQuote, zone *DeliveryZone, sf StorefrontConfig) error {
	if input.CustomerName == "" || input.CustomerPhone == "" {
		return ErrCustomerInfoRequired
	}
	if input.FulfillmentType == enums.FulfillmentDelivery {
		if zone == nil || input.DeliveryAddress == nil || *input.DeliveryAddress == "" {
			return ErrDeliveryAddressRequired
		}
		if !quote.MeetsZoneMinimum {
			return ErrDeliveryZoneMinOrder
		}
	}
	if input.PaymentMethod == enums.PaymentMethodTransfer && sf.PaymentMethods.TransferRequireProof {
		if input.PaymentProofKey == nil || strings.TrimSpace(*input.PaymentProofKey) == "" {
			return ErrTransferProofRequired
		}
	}
	return nil
}

func InitialPaymentStatus(method string, proofKey *string) string {
	if method == enums.PaymentMethodTransfer && proofKey != nil && strings.TrimSpace(*proofKey) != "" {
		return enums.PaymentStatusPendingVerification
	}
	return enums.PaymentStatusUnpaid
}

func ValidateOrderStatus(status string) error {
	if _, ok := enums.ValidOrderStatuses[status]; !ok {
		return ErrInvalidOrderStatus
	}
	return nil
}

func ValidatePaymentStatus(status string) error {
	if _, ok := enums.ValidPaymentStatuses[status]; !ok {
		return ErrInvalidPaymentStatus
	}
	return nil
}

func roundMoney(v float64) float64 {
	return math.Round(v*100) / 100
}
