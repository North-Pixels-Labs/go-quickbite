package routes

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/api/handlers"
    "github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/gin-gonic/gin"
)

type Router struct {
    authHandler    *handlers.AuthHandler
    authMiddleware *middleware.AuthMiddleware
    restaurantHandler *handlers.RestaurantHandler
    menuHandler       *handlers.MenuHandler
    zoneHandler       *handlers.DeliveryZoneHandler
    staffHandler      *handlers.StaffHandler
    menuOptionHandler *handlers.MenuOptionHandler
    discoveryHandler  *handlers.DiscoveryHandler
    orderHandler      *handlers.OrderHandler
    paymentHandler    *handlers.PaymentHandler
    notificationHandler *handlers.NotificationHandler
    adminHandler      *handlers.AdminHandler
    cartHandler       *handlers.CartHandler
    realtimeHandler   *handlers.RealtimeHandler
    realtimeRiderHandler *handlers.RealtimeRiderHandler
    financeHandler    *handlers.FinanceHandler
    favoriteHandler   *handlers.FavoriteHandler
    reviewHandler     *handlers.ReviewHandler
    riderHandler      *handlers.RiderHandler
    wsHandler         *handlers.WSHandler
    analyticsHandler  *handlers.AnalyticsHandler
}

func NewRouter(
    authHandler *handlers.AuthHandler,
    authMiddleware *middleware.AuthMiddleware,
    restaurantHandler *handlers.RestaurantHandler,
    menuHandler *handlers.MenuHandler,
    zoneHandler *handlers.DeliveryZoneHandler,
    staffHandler *handlers.StaffHandler,
    menuOptionHandler *handlers.MenuOptionHandler,
    discoveryHandler *handlers.DiscoveryHandler,
    orderHandler *handlers.OrderHandler,
    paymentHandler *handlers.PaymentHandler,
    notificationHandler *handlers.NotificationHandler,
    adminHandler *handlers.AdminHandler,
    cartHandler *handlers.CartHandler,
    realtimeHandler *handlers.RealtimeHandler,
    realtimeRiderHandler *handlers.RealtimeRiderHandler,
    financeHandler *handlers.FinanceHandler,
    favoriteHandler *handlers.FavoriteHandler,
    reviewHandler *handlers.ReviewHandler,
    riderHandler *handlers.RiderHandler,
    wsHandler *handlers.WSHandler,
    analyticsHandler *handlers.AnalyticsHandler,
) *Router {
    return &Router{
        authHandler:    authHandler,
        authMiddleware: authMiddleware,
        restaurantHandler: restaurantHandler,
        menuHandler:       menuHandler,
        zoneHandler:       zoneHandler,
        staffHandler:      staffHandler,
        menuOptionHandler: menuOptionHandler,
        discoveryHandler:  discoveryHandler,
        orderHandler:      orderHandler,
        paymentHandler:    paymentHandler,
        notificationHandler: notificationHandler,
        adminHandler:      adminHandler,
        cartHandler:       cartHandler,
        realtimeHandler:   realtimeHandler,
        realtimeRiderHandler: realtimeRiderHandler,
        financeHandler:    financeHandler,
        favoriteHandler:   favoriteHandler,
        reviewHandler:     reviewHandler,
        riderHandler:      riderHandler,
        wsHandler:         wsHandler,
        analyticsHandler:  analyticsHandler,
    }
}

func (r *Router) Setup(router *gin.Engine) {
    // API v1 group
    v1 := router.Group("/api/v1")

    // Public routes
    r.setupAuthRoutes(v1)
    r.setupDiscoveryRoutes(v1)
    r.setupPublicMenuRoutes(v1)
    v1.POST("/webhooks/paystack", r.paymentHandler.PaystackWebhook)

    // Protected routes (require authentication)
    protected := v1.Group("")
    protected.Use(r.authMiddleware.RequireAuth())
    {
        r.setupRestaurantRoutes(protected)
        r.setupOrderRoutes(protected)
        r.setupNotificationRoutes(protected)
        r.setupAdminRoutes(protected)
        r.setupCartRoutes(protected)
        r.setupRealtimeRoutes(protected)
        r.setupWSRoutes(protected)
        r.setupFinanceRoutes(protected)
        r.setupAnalyticsRoutes(protected)
        r.setupFavoritesRoutes(protected)
        r.setupRiderRoutes(protected)
        r.setupReviewRoutes(protected)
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

		// Registration
		auth.POST("/register", r.authHandler.Register)

		// Password login
		auth.POST("/login", r.authHandler.Login)

		// OTP Login - Email
		auth.POST("/login/email/send-otp", r.authHandler.SendEmailLoginOTP)
		auth.POST("/login/email/verify-otp", r.authHandler.LoginWithEmailOTP)

		// OTP Login - Phone
		auth.POST("/login/phone/send-otp", r.authHandler.SendPhoneLoginOTP)
		auth.POST("/login/phone/verify-otp", r.authHandler.LoginWithPhoneOTP)

		// Token refresh
		auth.POST("/refresh", r.authHandler.RefreshToken)

		// Logout (requires authentication)
		auth.POST("/logout", r.authMiddleware.RequireAuth(), r.authHandler.Logout)
		auth.POST("/logout/blacklist", r.authMiddleware.RequireAuth(), r.authHandler.LogoutWithBlacklist)
	}
}

func (r *Router) setupRestaurantRoutes(rg *gin.RouterGroup) {
    rest := rg.Group("/restaurants")
    {
        rest.POST("", r.restaurantHandler.CreateRestaurant)
        rest.PUT(":id", r.restaurantHandler.UpdateRestaurant)
        rest.GET(":id", r.restaurantHandler.GetRestaurant)
        rest.GET("", r.restaurantHandler.ListOwnerRestaurants)

        rest.POST(":id/menu/categories", r.menuHandler.CreateCategory)
        rest.PUT(":id/menu/categories/:categoryId", r.menuHandler.UpdateCategory)
        rest.DELETE(":id/menu/categories/:categoryId", r.menuHandler.DeleteCategory)

        rest.POST(":id/menu/items", r.menuHandler.CreateItem)
        rest.PUT(":id/menu/items/:itemId", r.menuHandler.UpdateItem)
        rest.DELETE(":id/menu/items/:itemId", r.menuHandler.DeleteItem)
        rest.POST(":id/menu/items/:itemId/image", r.menuHandler.UploadItemImage)
        rest.DELETE(":id/menu/items/:itemId/image", r.menuHandler.DeleteItemImage)
        rest.PUT(":id/menu/items/:itemId/availability", r.menuHandler.UpdateItemAvailability)
        rest.PUT(":id/menu/items/:itemId/price", r.menuHandler.UpdateItemPrice)

        rest.GET(":id/menu/items/:itemId/options", r.menuOptionHandler.ListOptions)
        rest.POST(":id/menu/items/:itemId/options", r.menuOptionHandler.CreateOption)
        rest.PUT(":id/menu/items/:itemId/options/:optionId", r.menuOptionHandler.UpdateOption)
        rest.DELETE(":id/menu/items/:itemId/options/:optionId", r.menuOptionHandler.DeleteOption)
        rest.GET(":id/menu/items/:itemId/options/:optionId/values", r.menuOptionHandler.ListOptionValues)
        rest.POST(":id/menu/items/:itemId/options/:optionId/values", r.menuOptionHandler.CreateOptionValue)
        rest.PUT(":id/menu/items/:itemId/options/:optionId/values/:valueId", r.menuOptionHandler.UpdateOptionValue)
        rest.DELETE(":id/menu/items/:itemId/options/:optionId/values/:valueId", r.menuOptionHandler.DeleteOptionValue)

        rest.GET(":id/zones", r.zoneHandler.ListZones)
        rest.POST(":id/zones", r.zoneHandler.CreateZone)
        rest.PUT(":id/zones/:zoneId", r.zoneHandler.UpdateZone)

        rest.GET(":id/staff", r.staffHandler.ListStaff)
        rest.POST(":id/staff", r.staffHandler.CreateStaff)
        rest.PUT(":id/staff/:staffId", r.staffHandler.UpdateStaff)

        rest.GET(":id/orders", r.orderHandler.ListRestaurantOrders)
    }
}

func (r *Router) setupOrderRoutes(rg *gin.RouterGroup) {
    rg.POST("/orders", r.orderHandler.CreateOrder)
    rg.GET("/orders/:id", r.orderHandler.GetOrderDetail)
    rg.PUT("/orders/:id/status", r.orderHandler.UpdateStatus)
    rg.POST("/orders/:id/confirm-delivery/code", r.orderHandler.ConfirmDeliveryWithCode)
    rg.POST("/orders/:id/confirm-delivery/qr", r.orderHandler.ConfirmDeliveryWithQR)
    rg.POST("/orders/:id/payments", r.paymentHandler.InitiatePayment)
    rg.POST("/orders/:id/assignments", r.orderHandler.CreateAssignments)
    rg.POST("/orders/:id/assignments/accept", r.orderHandler.AcceptAssignment)
    rg.GET("/orders/:id/status-history", r.orderHandler.ListStatusHistory)
}

func (r *Router) setupDiscoveryRoutes(rg *gin.RouterGroup) {
    d := rg.Group("/discovery")
    {
        d.GET("/restaurants", r.discoveryHandler.RestaurantsByCity)
        d.GET("/restaurants/near-me", r.authMiddleware.RequireAuth(), r.discoveryHandler.RestaurantsNearMe)
        d.GET("/restaurants/nearby", r.discoveryHandler.RestaurantsNearby)
    }
}

func (r *Router) setupPublicMenuRoutes(rg *gin.RouterGroup) {
    rg.GET("/restaurants/:id/menu/categories", r.menuHandler.ListCategories)
    rg.GET("/restaurants/:id/menu/items", r.menuHandler.ListItems)
}

func (r *Router) setupNotificationRoutes(rg *gin.RouterGroup) {
    n := rg.Group("/notifications")
    {
        n.GET("", r.notificationHandler.List)
        n.POST(":id/read", r.notificationHandler.MarkRead)
    }
}

func (r *Router) setupAdminRoutes(rg *gin.RouterGroup) {
    admin := rg.Group("/admin")
    admin.Use(r.authMiddleware.RequireUserType(models.UserTypeSuperAdmin))
    {
        v := admin.Group("/verification")
        v.GET("/restaurants", r.adminHandler.ListPendingRestaurants)
        v.PUT("/restaurants/:id/approve", r.adminHandler.ApproveRestaurant)
        v.PUT("/restaurants/:id/reject", r.adminHandler.RejectRestaurant)
        v.GET("/riders", r.adminHandler.ListPendingRiders)
        v.PUT("/riders/:id/approve", r.adminHandler.ApproveRider)
        v.PUT("/riders/:id/reject", r.adminHandler.RejectRider)

        s := admin.Group("/system-settings")
        s.GET("", r.adminHandler.ListSystemSettings)
        s.POST("", r.adminHandler.UpsertSystemSetting)
    }
}

func (r *Router) setupCartRoutes(rg *gin.RouterGroup) {
    cg := rg.Group("/cart")
    {
        cg.GET("", r.cartHandler.Get)
        cg.POST("/items", r.cartHandler.AddItem)
        cg.PUT("/items/:itemId", r.cartHandler.UpdateItem)
        cg.DELETE("/items/:itemId", r.cartHandler.RemoveItem)
        cg.POST("/clear", r.cartHandler.Clear)
    }
}

func (r *Router) setupRealtimeRoutes(rg *gin.RouterGroup) {
    rg.GET("/realtime/orders/:id/stream", r.realtimeHandler.StreamOrder)
    rg.GET("/realtime/riders/me/stream", r.authMiddleware.RequireUserType(models.UserTypeRider), r.realtimeRiderHandler.StreamMe)
}

func (r *Router) setupWSRoutes(rg *gin.RouterGroup) {
    rg.GET("/ws/orders/:id", r.wsHandler.OrdersStream)
    rg.GET("/ws/riders/me", r.authMiddleware.RequireUserType(models.UserTypeRider), r.wsHandler.RiderMeStream)
}

func (r *Router) setupFinanceRoutes(rg *gin.RouterGroup) {
    admin := rg.Group("/admin")
    admin.Use(r.authMiddleware.RequireUserType(models.UserTypeSuperAdmin))
    f := admin.Group("/payouts")
    f.GET("/restaurants/pending", r.financeHandler.ListPendingRestaurantPayouts)
    f.GET("/riders/pending", r.financeHandler.ListPendingRiderPayouts)
    f.POST("/restaurants/schedule", r.financeHandler.ScheduleRestaurantPayout)
    f.POST("/riders/schedule", r.financeHandler.ScheduleRiderPayout)
}

func (r *Router) setupFavoritesRoutes(rg *gin.RouterGroup) {
    f := rg.Group("/favorites")
    {
        f.GET("/restaurants", r.favoriteHandler.ListRestaurants)
        f.POST("/restaurants", r.favoriteHandler.AddRestaurant)
        f.DELETE("/restaurants/:id", r.favoriteHandler.RemoveRestaurant)
    }
}

func (r *Router) setupReviewRoutes(rg *gin.RouterGroup) {
    rg.POST("/reviews", r.reviewHandler.Create)
}
func (r *Router) setupRiderRoutes(rg *gin.RouterGroup) {
    rd := rg.Group("/riders")
    rd.Use(r.authMiddleware.RequireUserType(models.UserTypeRider))
    {
        rd.GET("/me", r.riderHandler.Me)
        rd.PUT("/me/online", r.riderHandler.SetOnline)
        rd.PUT("/me/availability", r.riderHandler.SetAvailable)
        rd.PUT("/me/location", r.riderHandler.UpdateLocation)
        rd.POST("/me/documents", r.riderHandler.AddDocument)
        rd.GET("/me/documents", r.riderHandler.ListDocuments)
        rd.GET("/me/requests", r.riderHandler.ListRequests)
        rd.PUT("/me/requests/:id/viewed", r.riderHandler.MarkRequestViewed)
        rd.PUT("/me/requests/:id/decline", r.riderHandler.DeclineRequest)
        rd.POST("/me/shifts", r.riderHandler.ScheduleShift)
        rd.PUT("/me/shifts/:id/start", r.riderHandler.StartShift)
        rd.PUT("/me/shifts/:id/end", r.riderHandler.EndShift)
        rd.GET("/me/shifts", r.riderHandler.ListShifts)
        rd.GET("/me/deliveries/active", r.riderHandler.ActiveDeliveries)
        rd.GET("/me/earnings/summary", r.riderHandler.EarningsSummary)
    }
}
func (r *Router) setupAnalyticsRoutes(rg *gin.RouterGroup) {
    a := rg.Group("/analytics")
    {
        // Admin platform
        admin := a.Group("/admin")
        admin.Use(r.authMiddleware.RequireUserType(models.UserTypeSuperAdmin))
        admin.POST("/aggregate/daily", r.analyticsHandler.AdminAggregateDaily)
        admin.GET("/platform", r.analyticsHandler.AdminListPlatform)
        admin.POST("/aggregate/weekly", r.analyticsHandler.AdminAggregateWeekly)
        admin.GET("/platform/weekly", r.analyticsHandler.AdminListPlatformWeekly)
        admin.POST("/aggregate/monthly", r.analyticsHandler.AdminAggregateMonthly)
        admin.GET("/platform/monthly", r.analyticsHandler.AdminListPlatformMonthly)

        // Restaurant owner analytics
        a.POST("/restaurants/:id/aggregate/daily", r.analyticsHandler.RestaurantAggregateDaily)
        a.GET("/restaurants/:id/daily", r.analyticsHandler.RestaurantListDaily)
        a.POST("/restaurants/:id/aggregate/weekly", r.analyticsHandler.RestaurantAggregateWeekly)
        a.GET("/restaurants/:id/weekly", r.analyticsHandler.RestaurantListWeekly)
        a.POST("/restaurants/:id/aggregate/monthly", r.analyticsHandler.RestaurantAggregateMonthly)
        a.GET("/restaurants/:id/monthly", r.analyticsHandler.RestaurantListMonthly)
    }
}
