package server

import (
	"context"

	agentadapter "zerebro/internal/adapter/agent"
	authadapter "zerebro/internal/adapter/auth"
	"zerebro/internal/adapter/config"
	httphandler "zerebro/internal/adapter/handler/http"
	whatsappadapter "zerebro/internal/adapter/messaging/whatsapp"
	"zerebro/internal/adapter/sheets"
	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/adapter/storage/postgres/repository"
	"zerebro/internal/adapter/storage/postgres/transaction"
	"zerebro/internal/adapter/storage/s3"
	"zerebro/internal/core/port"
	"zerebro/internal/core/service"
)

type App struct {
	Config    *config.Configuration
	DB        *postgres.DB
	TxManager port.TransactionManager
	Storage   port.ObjectStorage
	Handlers  *httphandler.Handlers
}

// Build wires the entire application in one composition root.
func Build(ctx context.Context, cfg *config.Configuration) *App {
	db := postgres.New(ctx, &cfg.DB)
	db.Migrate()

	txManager := transaction.NewTransactionManager(db)
	storage := s3.New(&cfg.Storage)
	sheetFetcher := sheets.New()

	// Auth crypto adapters
	hasher := authadapter.NewArgon2Hasher()
	tokenIssuer := authadapter.NewJWTIssuer(&cfg.Auth)

	// Repositories
	authRepo := repository.NewAuthRepository(db)
	orgRepo := repository.NewOrganizationRepository(db)
	storefrontRepo := repository.NewStorefrontRepository(db)
	catalogRepo := repository.NewCatalogRepository(db)
	deliveryZoneRepo := repository.NewDeliveryZoneRepository(db)
	couponRepo := repository.NewCouponRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	waRepo := repository.NewWhatsAppRepository(db)
	waGateway := whatsappadapter.NewMetaCloudClient()
	aiAgent := agentadapter.NewHTTPClient(&cfg.Agent)

	// Services
	authSvc := service.NewAuthService(authRepo, hasher, tokenIssuer, cfg.Auth.RefreshTTL)
	orgSvc := service.NewOrganizationService(orgRepo, authRepo, storefrontRepo, storage, txManager)
	storefrontSvc := service.NewStorefrontService(storefrontRepo, orgRepo, storage, cfg.App.RootDomain)
	catalogSvc := service.NewCatalogService(catalogRepo, orgRepo, storefrontRepo, storage, sheetFetcher, txManager)
	deliveryZoneSvc := service.NewDeliveryZoneService(deliveryZoneRepo, orgRepo, txManager)
	couponSvc := service.NewCouponService(couponRepo)
	orderSvc := service.NewOrderService(orderRepo, orgRepo, storefrontRepo, catalogRepo, deliveryZoneRepo, couponRepo, storage, txManager)
	waSvc := service.NewWhatsAppService(waRepo, orgRepo, storefrontRepo, waGateway, aiAgent, cfg.App.RootDomain)

	// Middlewares & HTTP Handlers
	middlewares := httphandler.NewMiddlewares(authSvc, orgSvc, cfg.Agent.InternalSecret)
	handlers := &httphandler.Handlers{
		Middlewares:  middlewares,
		Health:       httphandler.NewHealthHandler(),
		Auth:         httphandler.NewAuthHandler(authSvc, cfg.Auth),
		Organization: httphandler.NewOrganizationHandler(orgSvc),
		Storefront:   httphandler.NewStorefrontHandler(storefrontSvc),
		Catalog:      httphandler.NewCatalogHandler(catalogSvc),
		DeliveryZone: httphandler.NewDeliveryZoneHandler(deliveryZoneSvc),
		Coupon:       httphandler.NewCouponHandler(couponSvc),
		Order:        httphandler.NewOrderHandler(orderSvc),
		WhatsApp:     httphandler.NewWhatsAppHandler(waSvc),
	}

	return &App{
		Config:    cfg,
		DB:        db,
		TxManager: txManager,
		Storage:   storage,
		Handlers:  handlers,
	}
}

func (a *App) Close() {
	if a.DB != nil {
		a.DB.Close()
	}
}
