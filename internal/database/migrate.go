package database

import (
	"log"

	"github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
)

func AutoMigrate() error {
    log.Println("Running database migrations...")

	// First, run the token hash migration (one-time)
	if err := MigrateTokenHash(); err != nil {
		log.Printf("Warning: Token hash migration failed: %v", err)
		// Continue anyway - AutoMigrate will handle it
	}

    err := DB.AutoMigrate(
        &models.User{},
        &models.UserProfile{},
        &models.EmailVerification{},
        &models.PhoneVerification{},
        &models.RefreshToken{},
        &models.TokenBlacklist{},
        &models.Address{},
        &models.UserLocation{},
        &models.Restaurant{},
        &models.RestaurantStaff{},
        &models.MenuCategory{},
        &models.MenuItem{},
        &models.MenuItemOption{},
        &models.MenuItemOptionValue{},
        &models.Rider{},
        &models.RiderDocument{},
        &models.Order{},
        &models.OrderItem{},
        &models.OrderItemOption{},
        &models.OrderStatusHistory{},
        &models.PaymentMethod{},
        &models.Payment{},
        &models.Review{},
        &models.Notification{},
        &models.DeliveryZone{},
        &models.RiderOrderRequest{},
        &models.DeliveryConfirmation{},
        &models.SuperAdminAction{},
        &models.SystemSetting{},
        &models.OrderAnalytics{},
        &models.OrderNotification{},
        &models.Promotion{},
        &models.PromotionUsage{},
        &models.Cart{},
        &models.CartItem{},
        &models.LedgerEntry{},
        &models.RestaurantPayout{},
        &models.RiderPayout{},
        &models.FavoriteRestaurant{},
        &models.RiderShift{},
        &models.SummaryAnalytics{},
    )

	if err != nil {
		return err
	}

	log.Println("Database migrations completed successfully")
	return nil
}
