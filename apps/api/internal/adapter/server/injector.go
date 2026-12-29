package server

import (
	"context"
	"log/slog"
	"time"

	agentadapter "zerebro/internal/adapter/agent"
	authadapter "zerebro/internal/adapter/auth"
	"zerebro/internal/adapter/config"
	cryptoadapter "zerebro/internal/adapter/crypto"
	httphandler "zerebro/internal/adapter/handler/http"
	whatsappadapter "zerebro/internal/adapter/messaging/whatsapp"
	wsadapter "zerebro/internal/adapter/realtime/websocket"
	riveradapter "zerebro/internal/adapter/scheduler/river"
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
	Scheduler *riveradapter.Scheduler
	Handlers  *httphandler.Handlers
}

// Build wires the entire application in one composition root.
func Build(ctx context.Context, cfg *config.Configuration) *App {
	db := postgres.New(ctx, &cfg.DB)
	db.Migrate()

	txManager := transaction.NewTransactionManager(db)
	storage := s3.New(&cfg.Storage)
	sheetFetcher := sheets.New()

	// Crypto, Realtime WS Hub & River Scheduler (Postgres-backed, zero Redis)
	hasher := authadapter.NewArgon2Hasher()
	tokenIssuer := authadapter.NewJWTIssuer(&cfg.Auth)
	secretCipher := cryptoadapter.NewAESGCMCipher(cfg.Messaging.TokenEncryptionKey)
	wsHub := wsadapter.NewHub()
	wsTickets := wsadapter.NewTicketStore(cfg.Messaging.WSTicketTTL)

	scheduler, err := riveradapter.NewScheduler(ctx, db.Pool)
	if err != nil {
		slog.Error("failed to initialize river scheduler", "error", err)
		panic(err)
	}

	// Repositories & external clients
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
	waSvc := service.NewWhatsAppService(
		waRepo, orgRepo, storefrontRepo, waGateway, aiAgent,
		storage, secretCipher, scheduler, wsHub,
		cfg.App.RootDomain, cfg.Messaging.MetaAppSecret, cfg.Messaging.AIDebounce,
	)

	scheduler.BindWhatsAppService(waSvc)
	if err := scheduler.Start(ctx); err != nil {
		slog.Error("failed to start river scheduler", "error", err)
		panic(err)
	}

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
		Realtime:     httphandler.NewRealtimeHandler(wsHub, wsTickets, cfg.HTTP.CORSAllowedOrigins),
	}

	return &App{
		Config:    cfg,
		DB:        db,
		TxManager: txManager,
		Storage:   storage,
		Scheduler: scheduler,
		Handlers:  handlers,
	}
}

func (a *App) Close() {
	if a.Scheduler != nil {
		stopCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := a.Scheduler.Stop(stopCtx); err != nil {
			slog.Warn("river scheduler stop error", "error", err)
		}
	}
	if a.DB != nil {
		a.DB.Close()
	}
}
