package database

import (
	"log"

	"github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
)

func AutoMigrate() error {
	log.Println("Running database migrations...")

	err := DB.AutoMigrate(
		&models.User{},
		&models.UserProfile{},
		&models.EmailVerification{},
		&models.PhoneVerification{},
	)

	if err != nil {
		return err
	}

	log.Println("Database migrations completed successfully")
	return nil
}
