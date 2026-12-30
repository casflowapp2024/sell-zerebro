package httphandler

import "github.com/gin-gonic/gin"

type Handlers struct {
	Middlewares  *Middlewares
	Health       *HealthHandler
	Auth         *AuthHandler
	Organization *OrganizationHandler
	Storefront   *StorefrontHandler
	Catalog      *CatalogHandler
	DeliveryZone *DeliveryZoneHandler
	Coupon       *CouponHandler
	Order        *OrderHandler
	WhatsApp     *WhatsAppHandler
	Realtime     *RealtimeHandler
}

func RegisterRoutes(r *gin.Engine, h *Handlers) {
	r.GET("/health", h.Health.Check)

	// Public Auth
	authGroup := r.Group("/auth")
	{
		authGroup.POST("/register", h.Auth.Register)
		authGroup.POST("/login", h.Auth.Login)
		authGroup.POST("/refresh", h.Auth.Refresh)
		authGroup.POST("/logout", h.Auth.Logout)
		authGroup.GET("/me", h.Middlewares.RequireAuth(), h.Auth.Me)
	}

	// Authenticated Organizations, Storefront, Catalog & Delivery Zones
	orgs := r.Group("/orgs", h.Middlewares.RequireAuth())
	{
		orgs.POST("", h.Organization.Create)
		orgs.GET("", h.Organization.List)

		orgScoped := orgs.Group("/:org_id", h.Middlewares.RequireOrgMember())
		{
			orgScoped.GET("", h.Organization.Get)
			orgScoped.PATCH("", h.Middlewares.RequireOrgAdmin(), h.Organization.Update)
			orgScoped.POST("/logo", h.Middlewares.RequireOrgAdmin(), h.Organization.UploadLogo)

			orgScoped.GET("/storefront", h.Storefront.Get)
			orgScoped.PUT("/storefront", h.Middlewares.RequireOrgAdmin(), h.Storefront.Update)
			orgScoped.POST("/storefront/banner", h.Middlewares.RequireOrgAdmin(), h.Storefront.UploadBanner)

			// Custom Domains
			orgScoped.GET("/domains", h.Storefront.ListDomains)
			orgScoped.POST("/domains", h.Middlewares.RequireOrgAdmin(), h.Storefront.AddDomain)
			orgScoped.POST("/domains/:domain_id/verify", h.Middlewares.RequireOrgAdmin(), h.Storefront.VerifyDomain)
			orgScoped.DELETE("/domains/:domain_id", h.Middlewares.RequireOrgAdmin(), h.Storefront.DeleteDomain)

			// Catalog: Categories
			orgScoped.GET("/categories", h.Catalog.ListCategories)
			orgScoped.POST("/categories", h.Middlewares.RequireOrgAdmin(), h.Catalog.CreateCategory)
			orgScoped.PUT("/categories/:category_id", h.Middlewares.RequireOrgAdmin(), h.Catalog.UpdateCategory)
			orgScoped.DELETE("/categories/:category_id", h.Middlewares.RequireOrgAdmin(), h.Catalog.DeleteCategory)

			// Catalog: Products (with variants, stock, promotions, digital & modifiers)
			orgScoped.GET("/products", h.Catalog.ListProducts)
			orgScoped.POST("/products", h.Middlewares.RequireOrgAdmin(), h.Catalog.CreateProduct)
			orgScoped.POST("/products/image", h.Middlewares.RequireOrgAdmin(), h.Catalog.UploadProductImage)
			orgScoped.GET("/products/:product_id", h.Catalog.GetProduct)
			orgScoped.PUT("/products/:product_id", h.Middlewares.RequireOrgAdmin(), h.Catalog.UpdateProduct)
			orgScoped.DELETE("/products/:product_id", h.Middlewares.RequireOrgAdmin(), h.Catalog.DeleteProduct)

			// Catalog: Google Sheets links
			orgScoped.POST("/catalog/sheet-preview", h.Middlewares.RequireOrgAdmin(), h.Catalog.PreviewSheet)
			orgScoped.PUT("/catalog/sheet-link", h.Middlewares.RequireOrgAdmin(), h.Catalog.SaveSheetLink)
			orgScoped.GET("/catalog/sheet-links", h.Catalog.ListSheetLinks)
			orgScoped.DELETE("/catalog/sheet-link/:entity", h.Middlewares.RequireOrgAdmin(), h.Catalog.DeleteSheetLink)

			// Delivery Zones & Neighborhood Aliases
			orgScoped.GET("/delivery-zones", h.DeliveryZone.List)
			orgScoped.POST("/delivery-zones", h.Middlewares.RequireOrgAdmin(), h.DeliveryZone.Create)
			orgScoped.PUT("/delivery-zones/:zone_id", h.Middlewares.RequireOrgAdmin(), h.DeliveryZone.Update)
			orgScoped.DELETE("/delivery-zones/:zone_id", h.Middlewares.RequireOrgAdmin(), h.DeliveryZone.Delete)

			// Coupons
			orgScoped.GET("/coupons", h.Coupon.List)
			orgScoped.POST("/coupons", h.Middlewares.RequireOrgAdmin(), h.Coupon.Create)
			orgScoped.PUT("/coupons/:coupon_id", h.Middlewares.RequireOrgAdmin(), h.Coupon.Update)
			orgScoped.DELETE("/coupons/:coupon_id", h.Middlewares.RequireOrgAdmin(), h.Coupon.Delete)

			// Orders Management
			orgScoped.GET("/orders", h.Order.List)
			orgScoped.PATCH("/orders/:order_id/status", h.Order.UpdateStatus)
			orgScoped.PATCH("/orders/:order_id/payment-status", h.Order.UpdatePaymentStatus)

			// Native WhatsApp Business (Channel, Rules & Multi-Channel Inbox)
			orgScoped.GET("/whatsapp/channel", h.WhatsApp.GetChannel)
			orgScoped.PUT("/whatsapp/channel", h.Middlewares.RequireOrgAdmin(), h.WhatsApp.SaveChannel)
			orgScoped.POST("/whatsapp/channel/verify", h.Middlewares.RequireOrgAdmin(), h.WhatsApp.VerifyConnection)
			orgScoped.GET("/whatsapp/rules", h.WhatsApp.ListRules)
			orgScoped.POST("/whatsapp/rules", h.Middlewares.RequireOrgAdmin(), h.WhatsApp.CreateRule)
			orgScoped.DELETE("/whatsapp/rules/:rule_id", h.Middlewares.RequireOrgAdmin(), h.WhatsApp.DeleteRule)
			orgScoped.GET("/whatsapp/conversations", h.WhatsApp.ListConversations)
			orgScoped.GET("/whatsapp/conversations/:conv_id/messages", h.WhatsApp.ListMessages)
			orgScoped.GET("/whatsapp/conversations/:conv_id/context", h.WhatsApp.GetConversationContext)
			orgScoped.POST("/whatsapp/conversations/:conv_id/messages", h.WhatsApp.SendReply)
			orgScoped.POST("/whatsapp/conversations/:conv_id/media", h.WhatsApp.SendMedia)
			orgScoped.PATCH("/whatsapp/conversations/:conv_id/takeover", h.WhatsApp.SetTakeover)
			orgScoped.PATCH("/whatsapp/conversations/:conv_id/status", h.WhatsApp.SetStatus)

			// Realtime WebSocket single-use ticket
			orgScoped.POST("/ws/ticket", h.Realtime.IssueTicket)
		}
	}

	// Realtime WebSocket endpoint (authenticated via single-use ticket)
	r.GET("/ws", h.Realtime.ServeWS)

	// Direct Meta WhatsApp Cloud API Webhooks
	r.GET("/webhooks/whatsapp", h.WhatsApp.VerifyWebhook)
	r.POST("/webhooks/whatsapp", h.WhatsApp.ReceiveWebhook)

	// Public Storefront API (no auth required)
	public := r.Group("/public")
	{
		public.GET("/stores/:slug", h.Storefront.GetPublicBySlug)
		public.GET("/stores/:slug/catalog", h.Catalog.GetPublicCatalog)
		public.GET("/stores/:slug/products/:product_slug", h.Catalog.GetPublicProduct)
		public.GET("/stores/:slug/delivery-zones", h.DeliveryZone.ListPublic)
		public.POST("/stores/:slug/orders/quote", h.Order.QuotePublic)
		public.POST("/stores/:slug/orders", h.Order.CreatePublic)
		public.POST("/stores/:slug/payment-proof", h.Middlewares.RateLimitPaymentProofUpload(), h.Order.UploadPaymentProof)
		public.GET("/orders/:code", h.Order.GetPublicByCode)
	}

	// Internal routes (Next.js custom domain resolver + Caddy On-Demand TLS)
	internal := r.Group("/internal")
	{
		internal.GET("/domains/resolve", h.Middlewares.RequireInternalSecret(), h.Storefront.ResolveCustomDomain)
		internal.GET("/tls/allow", h.Storefront.AllowTLS)
	}
}
