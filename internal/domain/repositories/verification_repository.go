package repositories

import (
	"time"

	"github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
	"gorm.io/gorm"
)

type VerificationRepository struct {
	db *gorm.DB
}

func NewVerificationRepository(db *gorm.DB) *VerificationRepository {
	return &VerificationRepository{db: db}
}

// Email Verification Methods

func (r *VerificationRepository) CreateEmailVerification(verification *models.EmailVerification) error {
	return r.db.Create(verification).Error
}

func (r *VerificationRepository) FindLatestEmailVerification(email string) (*models.EmailVerification, error) {
	var verification models.EmailVerification
	err := r.db.Where("email = ?", email).
		Order("created_at DESC").
		First(&verification).Error
	if err != nil {
		return nil, err
	}
	return &verification, nil
}

func (r *VerificationRepository) UpdateEmailVerification(verification *models.EmailVerification) error {
	return r.db.Save(verification).Error
}

func (r *VerificationRepository) DeleteOldEmailVerifications(email string) error {
	return r.db.Where("email = ? AND verified_at IS NULL", email).Delete(&models.EmailVerification{}).Error
}

// Phone Verification Methods

func (r *VerificationRepository) CreatePhoneVerification(verification *models.PhoneVerification) error {
	return r.db.Create(verification).Error
}

func (r *VerificationRepository) FindLatestPhoneVerification(phone string) (*models.PhoneVerification, error) {
	var verification models.PhoneVerification
	err := r.db.Where("phone = ?", phone).
		Order("created_at DESC").
		First(&verification).Error
	if err != nil {
		return nil, err
	}
	return &verification, nil
}

func (r *VerificationRepository) UpdatePhoneVerification(verification *models.PhoneVerification) error {
	return r.db.Save(verification).Error
}

func (r *VerificationRepository) DeleteOldPhoneVerifications(phone string) error {
	return r.db.Where("phone = ? AND verified_at IS NULL", phone).Delete(&models.PhoneVerification{}).Error
}

// Cleanup expired verifications (can be run as a cron job)
func (r *VerificationRepository) CleanupExpiredVerifications() error {
	now := time.Now()

	// Delete expired email verifications
	if err := r.db.Where("expires_at < ? AND verified_at IS NULL", now).
		Delete(&models.EmailVerification{}).Error; err != nil {
		return err
	}

	// Delete expired phone verifications
	if err := r.db.Where("expires_at < ? AND verified_at IS NULL", now).
		Delete(&models.PhoneVerification{}).Error; err != nil {
		return err
	}

	return nil
}
