package routes

import (
	"github.com/North-Pixels-Labs/quick-bite/internal/api/handlers"
	"github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
	"github.com/gin-gonic/gin"
)

type Router struct {
	authHandler    *handlers.AuthHandler
	authMiddleware *middleware.AuthMiddleware
}

func NewRouter(
	authHandler *handlers.AuthHandler,
	authMiddleware *middleware.AuthMiddleware,
) *Router {
	return &Router{
		authHandler:    authHandler,
		authMiddleware: authMiddleware,
	}
}

func (r *Router) Setup(router *gin.Engine) {
	// API v1 group
	v1 := router.Group("/api/v1")

	// Public routes
	r.setupAuthRoutes(v1)

	// Protected routes (require authentication)
	protected := v1.Group("")
	protected.Use(r.authMiddleware.RequireAuth())
	{
		// Add protected routes here
	}
}

func (r *Router) setupAuthRoutes(rg *gin.RouterGroup) {
	auth := rg.Group("/auth")
	{
		// Email verification
		auth.POST("/email/send-otp", r.authHandler.SendEmailOTP)
		auth.POST("/email/verify-otp", r.authHandler.VerifyEmailOTP)

		// Phone verification
		auth.POST("/phone/send-otp", r.authHandler.SendPhoneOTP)
		auth.POST("/phone/verify-otp", r.authHandler.VerifyPhoneOTP)

		// Registration and login
		auth.POST("/register", r.authHandler.Register)
		auth.POST("/login", r.authHandler.Login)
	}
}
