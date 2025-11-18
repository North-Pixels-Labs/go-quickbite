package main

import (
    "log"
    "os"
    "time"

    "github.com/North-Pixels-Labs/quick-bite/internal/api/handlers"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/routes"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/swagger"
    "github.com/North-Pixels-Labs/quick-bite/internal/config"
    "github.com/North-Pixels-Labs/quick-bite/internal/database"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/auth"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/notification"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/discovery"
    payment "github.com/North-Pixels-Labs/quick-bite/internal/services/payment"
    order "github.com/North-Pixels-Labs/quick-bite/internal/services/order"
    rsvc "github.com/North-Pixels-Labs/quick-bite/internal/services/restaurant"
    admin "github.com/North-Pixels-Labs/quick-bite/internal/services/admin"
    cart "github.com/North-Pixels-Labs/quick-bite/internal/services/cart"
    realtime "github.com/North-Pixels-Labs/quick-bite/internal/services/realtime"
    finance "github.com/North-Pixels-Labs/quick-bite/internal/services/finance"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/upload"
    rider "github.com/North-Pixels-Labs/quick-bite/internal/services/rider"
    analytics "github.com/North-Pixels-Labs/quick-bite/internal/services/analytics"
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
    "github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run migrations
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(database.DB)
	verifyRepo := repositories.NewVerificationRepository(database.DB)
	refreshTokenRepo := repositories.NewRefreshTokenRepository(database.DB)
	blacklistRepo := repositories.NewTokenBlacklistRepository(database.DB)
    restaurantRepo := repositories.NewRestaurantRepository(database.DB)
	menuRepo := repositories.NewMenuRepository(database.DB)
    zoneRepo := repositories.NewDeliveryZoneRepository(database.DB)
    staffRepo := repositories.NewRestaurantStaffRepository(database.DB)
    optionRepo := repositories.NewMenuOptionRepository(database.DB)

	// Initialize services
	jwtService := auth.NewJWTService(cfg)
	smsService := notification.NewSMSService(cfg)
	emailService := notification.NewEmailService(cfg)
    authService := auth.NewAuthService(cfg, userRepo, verifyRepo, refreshTokenRepo, blacklistRepo, jwtService, smsService, emailService)
    restaurantService := rsvc.NewRestaurantService(cfg, userRepo, restaurantRepo, menuRepo, zoneRepo, staffRepo, optionRepo)
    discoveryService := discovery.NewDiscoveryService(userRepo, restaurantRepo)
    orderRepo := repositories.NewOrderRepository(database.DB)
    riderRepo := repositories.NewRiderRepository(database.DB)
    notifRepo := repositories.NewOrderNotificationRepository(database.DB)
    notifGeneralRepo := repositories.NewNotificationRepository(database.DB)
    riderReqRepo := repositories.NewRiderOrderRequestRepository(database.DB)
    promoRepo := repositories.NewPromotionRepository(database.DB)
    promoUsageRepo := repositories.NewPromotionUsageRepository(database.DB)
    redisHub := realtime.NewRedisHub(cfg)
    orderService := order.NewOrderService(cfg, userRepo, restaurantRepo, menuRepo, optionRepo, orderRepo, staffRepo, riderRepo, notifRepo, notifGeneralRepo, emailService, smsService, riderReqRepo, promoRepo, promoUsageRepo)
    orderService.SetPublisher(func(topic, msg string) { redisHub.Publish(topic, msg) })
    paymentRepo := repositories.NewPaymentRepository(database.DB)
    paymentService := payment.NewPaymentService(cfg, orderRepo, paymentRepo)
    settingRepo := repositories.NewSystemSettingRepository(database.DB)
    actionRepo := repositories.NewSuperAdminActionRepository(database.DB)
    adminService := admin.NewAdminService(cfg, restaurantRepo, riderRepo, settingRepo, actionRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
    restaurantHandler := handlers.NewRestaurantHandler(restaurantService)
    uploadService := upload.NewUploadService(cfg)
    menuHandler := handlers.NewMenuHandler(restaurantService, uploadService)
    zoneHandler := handlers.NewDeliveryZoneHandler(restaurantService)
    staffHandler := handlers.NewStaffHandler(restaurantService)
    menuOptionHandler := handlers.NewMenuOptionHandler(restaurantService)
    discoveryHandler := handlers.NewDiscoveryHandler(discoveryService)
    orderHandler := handlers.NewOrderHandler(orderService)
    paymentHandler := handlers.NewPaymentHandler(paymentService)
    notificationService := notification.NewNotificationService(notifGeneralRepo)
    notificationHandler := handlers.NewNotificationHandler(notificationService)
    cartRepo := repositories.NewCartRepository(database.DB)
    cartService := cart.NewCartService(cartRepo, menuRepo)
    cartHandler := handlers.NewCartHandler(cartService)
    realtimeHandler := handlers.NewRealtimeHandler(redisHub)
    realtimeRiderHandler := handlers.NewRealtimeRiderHandler(redisHub)
    wsHandler := handlers.NewWSHandler(redisHub)
    ledgerRepo := repositories.NewLedgerRepository(database.DB)
    restPayoutRepo := repositories.NewRestaurantPayoutRepository(database.DB)
    riderPayoutRepo := repositories.NewRiderPayoutRepository(database.DB)
    financeService := finance.NewFinanceService(ledgerRepo, restPayoutRepo, riderPayoutRepo)
    financeHandler := handlers.NewFinanceHandler(financeService)
    favoriteRepo := repositories.NewFavoriteRepository(database.DB)
    favoriteHandler := handlers.NewFavoriteHandler(favoriteRepo)
    reviewRepo := repositories.NewReviewRepository(database.DB)
    reviewHandler := handlers.NewReviewHandler(reviewRepo, restaurantRepo, riderRepo)
    riderDocRepo := repositories.NewRiderDocumentRepository(database.DB)
    riderShiftRepo := repositories.NewRiderShiftRepository(database.DB)
    riderService := rider.NewRiderService(riderRepo, riderDocRepo, riderReqRepo, riderShiftRepo, orderRepo)
    riderHandler := handlers.NewRiderHandler(riderService)
    adminHandler := handlers.NewAdminHandler(adminService)
    oaRepo := repositories.NewOrderAnalyticsRepository(database.DB)
    saRepo := repositories.NewSummaryAnalyticsRepository(database.DB)
    analyticsService := analytics.NewAnalyticsService(orderRepo, oaRepo, restaurantRepo, saRepo)
    analyticsHandler := handlers.NewAnalyticsHandler(analyticsService, restaurantRepo)
    // Simple daily aggregation scheduler (midnight local time)
    go func() {
        for {
            now := time.Now()
            next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
            dur := next.Sub(now)
            time.Sleep(dur)
            dt := time.Now().Add(-24 * time.Hour)
            _, _ = analyticsService.AggregatePlatformDaily(dt)
            // Aggregate per verified restaurant
            if rests, err := restaurantRepo.ListActiveVerifiedWithAddress(); err == nil {
                for i := range rests {
                    _, _ = analyticsService.AggregateRestaurantDaily(dt, rests[i].ID)
                }
            }
        }
    }()

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtService, authService)

	// Set Gin mode
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize router
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "QuickBite API is running",
		})
	})

    // Setup routes
    router := routes.NewRouter(authHandler, authMiddleware, restaurantHandler, menuHandler, zoneHandler, staffHandler, menuOptionHandler, discoveryHandler, orderHandler, paymentHandler, notificationHandler, adminHandler, cartHandler, realtimeHandler, realtimeRiderHandler, financeHandler, favoriteHandler, reviewHandler, riderHandler, wsHandler, analyticsHandler)
    r.Static("/uploads", cfg.Upload.Path)
    if err := os.MkdirAll(cfg.Upload.Path, 0755); err != nil {
        log.Printf("Failed to ensure upload dir: %v", err)
    }
    router.Setup(r)

    r.GET("/openapi.json", func(c *gin.Context) {
        b, err := swagger.GenerateSpec(r, "QuickBite API", "1.0.0")
        if err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
            return
        }
        c.Data(200, "application/json", b)
    })
    r.GET("/swagger", func(c *gin.Context) { c.Redirect(302, "/swagger/index.html") })
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/openapi.json")))

	// Start server
	log.Printf("Server starting on port %s", cfg.Server.Port)
	log.Printf("Environment: %s", cfg.Server.Env)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
