package main

import (
	"log"

	"github.com/North-Pixels-Labs/quick-bite/internal/api/handlers"
	"github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
	"github.com/North-Pixels-Labs/quick-bite/internal/api/routes"
	"github.com/North-Pixels-Labs/quick-bite/internal/config"
	"github.com/North-Pixels-Labs/quick-bite/internal/database"
	"github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
	"github.com/North-Pixels-Labs/quick-bite/internal/services/auth"
	"github.com/North-Pixels-Labs/quick-bite/internal/services/notification"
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

	// Initialize services
	jwtService := auth.NewJWTService(cfg)
	smsService := notification.NewSMSService(cfg)
	emailService := notification.NewEmailService(cfg)
	authService := auth.NewAuthService(cfg, userRepo, verifyRepo, refreshTokenRepo, blacklistRepo, jwtService, smsService, emailService)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)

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
	router := routes.NewRouter(authHandler, authMiddleware)
	router.Setup(r)

	// Start server
	log.Printf("Server starting on port %s", cfg.Server.Port)
	log.Printf("Environment: %s", cfg.Server.Env)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
