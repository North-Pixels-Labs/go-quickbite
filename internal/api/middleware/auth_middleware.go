package middleware

import (
	"net/http"
	"strings"

	"github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
	"github.com/North-Pixels-Labs/quick-bite/internal/services/auth"
	"github.com/North-Pixels-Labs/quick-bite/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	AuthorizationHeader = "Authorization"
	UserIDKey           = "user_id"
	UserEmailKey        = "user_email"
	UserTypeKey         = "user_type"
)

type AuthMiddleware struct {
	jwtService  *auth.JWTService
	authService *auth.AuthService
}

func NewAuthMiddleware(jwtService *auth.JWTService, authService *auth.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		jwtService:  jwtService,
		authService: authService,
	}
}

// RequireAuth validates JWT token and sets user info in context
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Authorization header required")
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid authorization header format")
			c.Abort()
			return
		}

		token := parts[1]

		// Check if token is blacklisted
		isBlacklisted, err := m.authService.IsTokenBlacklisted(token)
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to validate token")
			c.Abort()
			return
		}
		if isBlacklisted {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Token has been revoked")
			c.Abort()
			return
		}

		claims, err := m.jwtService.ValidateToken(token)
		if err != nil {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or expired token")
			c.Abort()
			return
		}

		// Set user info in context
		c.Set(UserIDKey, claims.UserID)
		c.Set(UserEmailKey, claims.Email)
		c.Set(UserTypeKey, claims.UserType)

		c.Next()
	}
}

// RequireUserType restricts access to specific user types
func (m *AuthMiddleware) RequireUserType(allowedTypes ...models.UserType) gin.HandlerFunc {
	return func(c *gin.Context) {
		userType, exists := c.Get(UserTypeKey)
		if !exists {
			utils.ErrorResponse(c, http.StatusUnauthorized, "User type not found in context")
			c.Abort()
			return
		}

		ut := userType.(models.UserType)
		for _, allowed := range allowedTypes {
			if ut == allowed {
				c.Next()
				return
			}
		}

		utils.ErrorResponse(c, http.StatusForbidden, "Access denied for this user type")
		c.Abort()
	}
}

// GetUserID extracts user ID from context
func GetUserID(c *gin.Context) (uuid.UUID, error) {
	userID, exists := c.Get(UserIDKey)
	if !exists {
		return uuid.Nil, utils.ErrUnauthorized
	}
	return userID.(uuid.UUID), nil
}

// GetUserEmail extracts user email from context
func GetUserEmail(c *gin.Context) (string, error) {
	email, exists := c.Get(UserEmailKey)
	if !exists {
		return "", utils.ErrUnauthorized
	}
	return email.(string), nil
}

// GetUserType extracts user type from context
func GetUserType(c *gin.Context) (models.UserType, error) {
	userType, exists := c.Get(UserTypeKey)
	if !exists {
		return "", utils.ErrUnauthorized
	}
	return userType.(models.UserType), nil
}
