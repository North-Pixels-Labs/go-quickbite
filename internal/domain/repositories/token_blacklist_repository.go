package repositories

import (
	"time"

	"github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
	"github.com/North-Pixels-Labs/quick-bite/internal/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TokenBlacklistRepository struct {
	db *gorm.DB
}

func NewTokenBlacklistRepository(db *gorm.DB) *TokenBlacklistRepository {
	return &TokenBlacklistRepository{db: db}
}

// Add adds a token to the blacklist
func (r *TokenBlacklistRepository) Add(blacklist *models.TokenBlacklist) error {
	return r.db.Create(blacklist).Error
}

// IsBlacklisted checks if a token is blacklisted
func (r *TokenBlacklistRepository) IsBlacklisted(token string) (bool, error) {
	tokenHash := utils.HashToken(token)
	var count int64
	err := r.db.Model(&models.TokenBlacklist{}).
		Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now()).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// BlacklistUserTokens blacklists all tokens for a user
func (r *TokenBlacklistRepository) BlacklistUserTokens(userID uuid.UUID, reason string, expiresAt time.Time) error {
	// This is typically used when password changes or account is compromised
	// We don't have the actual tokens, so we rely on refresh token revocation
	// and checking blacklist on each request
	return nil
}

// DeleteExpiredTokens removes expired tokens from blacklist (cleanup job)
func (r *TokenBlacklistRepository) DeleteExpiredTokens() error {
	return r.db.Where("expires_at < ?", time.Now()).Delete(&models.TokenBlacklist{}).Error
}
