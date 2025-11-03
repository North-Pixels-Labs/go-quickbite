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
	)

	if err != nil {
		return err
	}

	log.Println("Database migrations completed successfully")
	return nil
}
