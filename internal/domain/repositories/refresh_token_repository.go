package repositories

import (
	"time"

	"github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
	"github.com/North-Pixels-Labs/quick-bite/internal/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RefreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

// Create creates a new refresh token
func (r *RefreshTokenRepository) Create(token *models.RefreshToken) error {
	return r.db.Create(token).Error
}

// FindByToken finds a refresh token by token string
func (r *RefreshTokenRepository) FindByToken(token string) (*models.RefreshToken, error) {
	tokenHash := utils.HashToken(token)
	var refreshToken models.RefreshToken
	err := r.db.Where("token_hash = ?", tokenHash).First(&refreshToken).Error
	if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

// FindByUserID finds all refresh tokens for a user
func (r *RefreshTokenRepository) FindByUserID(userID uuid.UUID) ([]models.RefreshToken, error) {
	var tokens []models.RefreshToken
	err := r.db.Where("user_id = ? AND is_revoked = false", userID).Find(&tokens).Error
	return tokens, err
}

// RevokeToken revokes a specific refresh token
func (r *RefreshTokenRepository) RevokeToken(token string) error {
	tokenHash := utils.HashToken(token)
	return r.db.Model(&models.RefreshToken{}).
		Where("token_hash = ?", tokenHash).
		Update("is_revoked", true).Error
}

// RevokeAllUserTokens revokes all refresh tokens for a user
func (r *RefreshTokenRepository) RevokeAllUserTokens(userID uuid.UUID) error {
	return r.db.Model(&models.RefreshToken{}).
		Where("user_id = ?", userID).
		Update("is_revoked", true).Error
}

// DeleteExpiredTokens removes expired tokens (cleanup job)
func (r *RefreshTokenRepository) DeleteExpiredTokens() error {
	return r.db.Where("expires_at < ?", time.Now()).Delete(&models.RefreshToken{}).Error
}

// DeleteRevokedTokens removes revoked tokens older than specified duration
func (r *RefreshTokenRepository) DeleteRevokedTokens(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return r.db.Where("is_revoked = true AND updated_at < ?", cutoff).
		Delete(&models.RefreshToken{}).Error
}
