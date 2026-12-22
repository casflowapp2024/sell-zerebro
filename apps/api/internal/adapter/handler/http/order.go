package httphandler

import (
	"io"
	"net/http"
	"strconv"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	svc port.OrderService
}

func NewOrderHandler(svc port.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

type createOrderRequest struct {
	CustomerName    string                  `json:"customer_name"`
	CustomerPhone   string                  `json:"customer_phone"`
	CustomerEmail   *string                 `json:"customer_email,omitempty"`
	FulfillmentType string                  `json:"fulfillment_type" binding:"required"`
	DeliveryZoneID  *int64                  `json:"delivery_zone_id,omitempty"`
	DeliveryAddress *string                 `json:"delivery_address,omitempty"`
	DeliveryDetails *string                 `json:"delivery_details,omitempty"`
	ScheduledFor    *time.Time              `json:"scheduled_for,omitempty"`
	PaymentMethod   string                  `json:"payment_method" binding:"required"`
	PaymentProofKey *string                 `json:"payment_proof_key,omitempty"`
	CouponCode      *string                 `json:"coupon_code,omitempty"`
	Notes           *string                 `json:"notes,omitempty"`
	Items           []domain.OrderItemInput `json:"items" binding:"required,min=1"`
}

type orderResponse struct {
	ID               int64              `json:"id"`
	PublicCode       string             `json:"public_code"`
	Source           string             `json:"source"`
	CustomerName     string             `json:"customer_name"`
	CustomerPhone    string             `json:"customer_phone"`
	CustomerEmail    *string            `json:"customer_email,omitempty"`
	FulfillmentType  string             `json:"fulfillment_type"`
	DeliveryZoneID   *int64             `json:"delivery_zone_id,omitempty"`
	DeliveryZoneName *string            `json:"delivery_zone_name,omitempty"`
	DeliveryAddress  *string            `json:"delivery_address,omitempty"`
	DeliveryDetails  *string            `json:"delivery_details,omitempty"`
	ScheduledFor     *time.Time         `json:"scheduled_for,omitempty"`
	Subtotal         float64            `json:"subtotal"`
	DeliveryCost     float64            `json:"delivery_cost"`
	PaymentFee       float64            `json:"payment_fee"`
	Discount         float64            `json:"discount"`
	CouponCode       *string            `json:"coupon_code,omitempty"`
	Total            float64            `json:"total"`
	Status           string             `json:"status"`
	PaymentMethod    string             `json:"payment_method"`
	PaymentStatus    string             `json:"payment_status"`
	PaymentProofKey  *string            `json:"payment_proof_key,omitempty"`
	PaymentProofURL  *string            `json:"payment_proof_url,omitempty"`
	Notes            *string            `json:"notes,omitempty"`
	Items            []domain.OrderItem `json:"items"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

func toOrderResponse(o *domain.Order) orderResponse {
	return orderResponse{
		ID:               o.ID,
		PublicCode:       o.PublicCode,
		Source:           o.Source,
		CustomerName:     o.CustomerName,
		CustomerPhone:    o.CustomerPhone,
		CustomerEmail:    o.CustomerEmail,
		FulfillmentType:  o.FulfillmentType,
		DeliveryZoneID:   o.DeliveryZoneID,
		DeliveryZoneName: o.DeliveryZoneName,
		DeliveryAddress:  o.DeliveryAddress,
		DeliveryDetails:  o.DeliveryDetails,
		ScheduledFor:     o.ScheduledFor,
		Subtotal:         o.Subtotal,
		DeliveryCost:     o.DeliveryCost,
		PaymentFee:       o.PaymentFee,
		Discount:         o.Discount,
		CouponCode:       o.CouponCode,
		Total:            o.Total,
		Status:           o.Status,
		PaymentMethod:    o.PaymentMethod,
		PaymentStatus:    o.PaymentStatus,
		PaymentProofKey:  o.PaymentProofKey,
		PaymentProofURL:  o.ResolvedPaymentProofURL,
		Notes:            o.Notes,
		Items:            o.Items,
		CreatedAt:        o.CreatedAt,
		UpdatedAt:        o.UpdatedAt,
	}
}

func toOrderInput(req createOrderRequest) domain.CreateOrderInput {
	return domain.CreateOrderInput{
		Source:          enums.OrderSourceStorefront,
		CustomerName:    req.CustomerName,
		CustomerPhone:   req.CustomerPhone,
		CustomerEmail:   req.CustomerEmail,
		FulfillmentType: req.FulfillmentType,
		DeliveryZoneID:  req.DeliveryZoneID,
		DeliveryAddress: req.DeliveryAddress,
		DeliveryDetails: req.DeliveryDetails,
		ScheduledFor:    req.ScheduledFor,
		PaymentMethod:   req.PaymentMethod,
		PaymentProofKey: req.PaymentProofKey,
		CouponCode:      req.CouponCode,
		Notes:           req.Notes,
		Items:           req.Items,
	}
}

func (h *OrderHandler) QuotePublic(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	quote, err := h.svc.QuotePublic(c.Request.Context(), c.Param("slug"), toOrderInput(req))
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, quote)
}

func (h *OrderHandler) CreatePublic(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	order, err := h.svc.CreatePublic(c.Request.Context(), c.Param("slug"), toOrderInput(req))
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, toOrderResponse(order))
}

func (h *OrderHandler) UploadPaymentProof(c *gin.Context) {
	fileHeader, err := c.FormFile(enums.FormFieldImage)
	if err != nil {
		handleError(c, domain.ErrImageRequired)
		return
	}
	if fileHeader.Size > enums.MaxPaymentProofImageBytes {
		handleError(c, domain.ErrImageTooLarge)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, enums.MaxPaymentProofImageBytes+1))
	if err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}

	uploaded, err := h.svc.UploadPaymentProof(c.Request.Context(), c.Param("slug"), data)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusCreated, gin.H{"proof_key": uploaded.ImageKey})
}

func (h *OrderHandler) GetPublicByCode(c *gin.Context) {
	order, err := h.svc.GetPublicByCode(c.Request.Context(), c.Param("code"))
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toOrderResponse(order))
}

func (h *OrderHandler) List(c *gin.Context) {
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	orders, err := h.svc.ListByOrg(c.Request.Context(), orgID, c.Query("status"))
	if err != nil {
		handleError(c, err)
		return
	}
	out := make([]orderResponse, len(orders))
	for i := range orders {
		out[i] = toOrderResponse(&orders[i])
	}
	handleSuccess(c, http.StatusOK, out)
}

type statusUpdateRequest struct {
	Status string `json:"status" binding:"required"`
}

func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("order_id"), 10, 64)
	if err != nil || orderID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	var req statusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	order, err := h.svc.UpdateStatus(c.Request.Context(), orgID, orderID, req.Status)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toOrderResponse(order))
}

type paymentStatusUpdateRequest struct {
	PaymentStatus string `json:"payment_status" binding:"required"`
}

func (h *OrderHandler) UpdatePaymentStatus(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("order_id"), 10, 64)
	if err != nil || orderID <= 0 {
		handleError(c, domain.ErrBadInput)
		return
	}
	var req paymentStatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}
	orgID := c.GetInt64(enums.ContextKeyOrgID)
	order, err := h.svc.UpdatePaymentStatus(c.Request.Context(), orgID, orderID, req.PaymentStatus)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, toOrderResponse(order))
}
