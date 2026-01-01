package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/North-Pixels-Labs/quick-bite/internal/config"
	"github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
	"github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
	"github.com/North-Pixels-Labs/quick-bite/internal/services/notification"
	"github.com/North-Pixels-Labs/quick-bite/internal/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrUserExists          = errors.New("user already exists")
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidOTP          = errors.New("invalid or expired OTP")
	ErrMaxAttemptsExceeded = errors.New("maximum OTP attempts exceeded")
	ErrOTPExpired          = errors.New("OTP has expired")
)

type AuthService struct {
	cfg              *config.Config
	userRepo         *repositories.UserRepository
	riderRepo        *repositories.RiderRepository
	verifyRepo       *repositories.VerificationRepository
	refreshTokenRepo *repositories.RefreshTokenRepository
	blacklistRepo    *repositories.TokenBlacklistRepository
	jwtService       *JWTService
	smsService       *notification.SMSService
	emailService     *notification.EmailService
}

func NewAuthService(
	cfg *config.Config,
	userRepo *repositories.UserRepository,
	riderRepo *repositories.RiderRepository,
	verifyRepo *repositories.VerificationRepository,
	refreshTokenRepo *repositories.RefreshTokenRepository,
	blacklistRepo *repositories.TokenBlacklistRepository,
	jwtService *JWTService,
	smsService *notification.SMSService,
	emailService *notification.EmailService,
) *AuthService {
	return &AuthService{
		cfg:              cfg,
		userRepo:         userRepo,
		riderRepo:        riderRepo,
		verifyRepo:       verifyRepo,
		refreshTokenRepo: refreshTokenRepo,
		blacklistRepo:    blacklistRepo,
		jwtService:       jwtService,
		smsService:       smsService,
		emailService:     emailService,
	}
}

// RegisterRequest represents registration data
type RegisterRequest struct {
    Email    string          `json:"email" binding:"required,email"`
    Phone    string          `json:"phone" binding:"required"`
    Password *string         `json:"password,omitempty"`
    UserType models.UserType `json:"user_type" binding:"required"`
    FirstName   *string      `json:"first_name,omitempty"`
    LastName    *string      `json:"last_name,omitempty"`
    Preferences *string      `json:"preferences,omitempty"`
    Location    *struct {
        Label        *string  `json:"label,omitempty"`
        AddressLine1 string   `json:"address_line_1" binding:"required_without=Latitude Longitude"`
        AddressLine2 *string  `json:"address_line_2,omitempty"`
        Landmark     *string  `json:"landmark,omitempty"`
        Area         *string  `json:"area,omitempty"`
        City         string   `json:"city" binding:"required_without=Latitude Longitude"`
        Region       string   `json:"region" binding:"required_without=Latitude Longitude"`
        Latitude     *float64 `json:"latitude,omitempty"`
        Longitude    *float64 `json:"longitude,omitempty"`
        IsDefault    bool     `json:"is_default"`
        DeliveryInstructions *string `json:"delivery_instructions,omitempty"`
    } `json:"location,omitempty"`
}

// SendEmailOTP sends OTP to email for verification
func (s *AuthService) SendEmailOTP(ctx context.Context, email string) error {
	// Delete old unverified OTPs
	s.verifyRepo.DeleteOldEmailVerifications(email)

	// Generate OTP
	otp, err := utils.GenerateOTP()
	if err != nil {
		return fmt.Errorf("failed to generate OTP: %w", err)
	}

	// Create verification record
	verification := &models.EmailVerification{
		Email:     email,
		OTPCode:   otp,
		ExpiresAt: time.Now().Add(time.Duration(s.cfg.OTP.ExpiryMinutes) * time.Minute),
	}

	if err := s.verifyRepo.CreateEmailVerification(verification); err != nil {
		return fmt.Errorf("failed to create verification: %w", err)
	}

	// Send email with OTP
	if err := s.emailService.SendOTP(ctx, email, otp, "email verification"); err != nil {
		// Log error but don't fail - still print to console as fallback
		fmt.Printf("Failed to send email OTP: %v\n", err)
		fmt.Printf("Email OTP for %s: %s\n", email, otp)
		return nil
	}

	// Also print to console for development
	if s.cfg.Server.Env == "development" {
		fmt.Printf("Email OTP for %s: %s\n", email, otp)
	}

	return nil
}

// VerifyEmailOTP verifies the email OTP code
func (s *AuthService) VerifyEmailOTP(ctx context.Context, email, otpCode string) error {
	verification, err := s.verifyRepo.FindLatestEmailVerification(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalidOTP
		}
		return err
	}

	// Check if already verified
	if verification.IsVerified() {
		return errors.New("email already verified")
	}

	// Check attempts
	if verification.Attempts >= s.cfg.OTP.MaxAttempts {
		return ErrMaxAttemptsExceeded
	}

	// Increment attempts
	verification.Attempts++
	if err := s.verifyRepo.UpdateEmailVerification(verification); err != nil {
		return err
	}

	// Check if expired
	if verification.IsExpired() {
		return ErrOTPExpired
	}

	// Verify OTP
	if verification.OTPCode != otpCode {
		return ErrInvalidOTP
	}

	// Mark as verified
	now := time.Now()
	verification.VerifiedAt = &now
	return s.verifyRepo.UpdateEmailVerification(verification)
}

// SendPhoneOTP sends OTP to phone for verification
func (s *AuthService) SendPhoneOTP(ctx context.Context, phone string) error {
	// Delete old unverified OTPs
	s.verifyRepo.DeleteOldPhoneVerifications(phone)

	// Generate OTP
	otp, err := utils.GenerateOTP()
	if err != nil {
		return fmt.Errorf("failed to generate OTP: %w", err)
	}

	// Create verification record
	verification := &models.PhoneVerification{
		Phone:     phone,
		OTPCode:   otp,
		ExpiresAt: time.Now().Add(time.Duration(s.cfg.OTP.ExpiryMinutes) * time.Minute),
	}

	if err := s.verifyRepo.CreatePhoneVerification(verification); err != nil {
		return fmt.Errorf("failed to create verification: %w", err)
	}

	// Send SMS with OTP
	if err := s.smsService.SendRegistrationOTP(ctx, phone, otp); err != nil {
		return fmt.Errorf("failed to send SMS: %w", err)
	}

	return nil
}

// VerifyPhoneOTP verifies the phone OTP code
func (s *AuthService) VerifyPhoneOTP(ctx context.Context, phone, otpCode string) error {
	verification, err := s.verifyRepo.FindLatestPhoneVerification(phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalidOTP
		}
		return err
	}

	// Check if already verified
	if verification.IsVerified() {
		return errors.New("phone already verified")
	}

	// Check attempts
	if verification.Attempts >= s.cfg.OTP.MaxAttempts {
		return ErrMaxAttemptsExceeded
	}

	// Increment attempts
	verification.Attempts++
	if err := s.verifyRepo.UpdatePhoneVerification(verification); err != nil {
		return err
	}

	// Check if expired
	if verification.IsExpired() {
		return ErrOTPExpired
	}

	// Verify OTP
	if verification.OTPCode != otpCode {
		return ErrInvalidOTP
	}

	// Mark as verified
	now := time.Now()
	verification.VerifiedAt = &now
	return s.verifyRepo.UpdatePhoneVerification(verification)
}

// Register creates a new user account
func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) (*models.User, *TokenPair, error) {
	// Check if email is verified
	emailVerification, err := s.verifyRepo.FindLatestEmailVerification(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errors.New("email verification not found. Please request and verify OTP first")
		}
		return nil, nil, fmt.Errorf("failed to check email verification: %w", err)
	}
	if !emailVerification.IsVerified() {
		return nil, nil, errors.New("email not verified. Please verify your email OTP first")
	}

	// Check if phone is verified
	phoneVerification, err := s.verifyRepo.FindLatestPhoneVerification(req.Phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errors.New("phone verification not found. Please request and verify OTP first")
		}
		return nil, nil, fmt.Errorf("failed to check phone verification: %w", err)
	}
	if !phoneVerification.IsVerified() {
		return nil, nil, errors.New("phone not verified. Please verify your phone OTP first")
	}

	// Check if user already exists
	if _, err := s.userRepo.FindByEmail(req.Email); err == nil {
		return nil, nil, ErrUserExists
	}

	// Hash password if provided
	var passwordHash *string
	if req.Password != nil && *req.Password != "" {
		hash, err := utils.HashPassword(*req.Password)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to hash password: %w", err)
		}
		passwordHash = &hash
	}

	// Create user
	now := time.Now()
	user := &models.User{
		Email:           req.Email,
		Phone:           req.Phone,
		PasswordHash:    passwordHash,
		UserType:        req.UserType,
		IsActive:        true,
		IsVerified:      true,
		EmailVerifiedAt: &now,
		PhoneVerifiedAt: &now,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, nil, fmt.Errorf("failed to create user: %w", err)
	}

    // Create rider record if user type is rider
    if req.UserType == models.UserTypeRider {
        rider := &models.Rider{
            UserID:            user.ID,
            VehicleType:       "motorcycle", // Default vehicle type
            VerificationStatus: "pending",
        }
        if err := s.riderRepo.Create(rider); err != nil {
            return nil, nil, fmt.Errorf("failed to create rider record: %w", err)
        }
    }

    // Create user profile
    profile := &models.UserProfile{
        UserID:    user.ID,
        FirstName: req.FirstName,
        LastName:  req.LastName,
        Preferences: req.Preferences,
    }
    if err := s.userRepo.CreateProfile(profile); err != nil {
        return nil, nil, fmt.Errorf("failed to create profile: %w", err)
    }

    // Optionally create user location
    if req.Location != nil {
        // If lat/lng provided without address lines, still allow storage
        ul := &models.UserLocation{
            UserID:       user.ID,
            Label:        req.Location.Label,
            AddressLine1: req.Location.AddressLine1,
            AddressLine2: req.Location.AddressLine2,
            Landmark:     req.Location.Landmark,
            Area:         req.Location.Area,
            City:         req.Location.City,
            Region:       req.Location.Region,
            IsDefault:    req.Location.IsDefault,
            DeliveryInstructions: req.Location.DeliveryInstructions,
        }
        if req.Location.Latitude != nil {
            ul.Latitude = *req.Location.Latitude
        }
        if req.Location.Longitude != nil {
            ul.Longitude = *req.Location.Longitude
        }
        if err := s.userRepo.CreateLocation(ul); err != nil {
            return nil, nil, fmt.Errorf("failed to create user location: %w", err)
        }
    }

	// Generate token pair (access + refresh)
	tokenPair, err := s.jwtService.GenerateTokenPair(user)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Store refresh token in database
	refreshToken := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(tokenPair.RefreshToken),
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshTokenExpiry),
	}
	if err := s.refreshTokenRepo.Create(refreshToken); err != nil {
		return nil, nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return user, tokenPair, nil
}

// Login authenticates a user
func (s *AuthService) Login(ctx context.Context, email, password string) (*models.User, *TokenPair, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}

	// Check if user is active
	if !user.IsActive {
		return nil, nil, errors.New("account is deactivated")
	}

	// Verify password
	if user.PasswordHash == nil || !utils.CheckPassword(password, *user.PasswordHash) {
		return nil, nil, ErrInvalidCredentials
	}

	// Update last login
	now := time.Now()
	user.LastLogin = &now
	if err := s.userRepo.Update(user); err != nil {
		return nil, nil, err
	}

	// Generate token pair (access + refresh)
	tokenPair, err := s.jwtService.GenerateTokenPair(user)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Store refresh token in database
	refreshToken := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(tokenPair.RefreshToken),
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshTokenExpiry),
	}
	if err := s.refreshTokenRepo.Create(refreshToken); err != nil {
		return nil, nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return user, tokenPair, nil
}

// RefreshAccessToken generates a new access token using a refresh token
func (s *AuthService) RefreshAccessToken(ctx context.Context, refreshTokenString string) (*TokenPair, error) {
	// Validate refresh token JWT
	claims, err := s.jwtService.ValidateToken(refreshTokenString)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// Check if it's actually a refresh token
	if claims.TokenType != RefreshToken {
		return nil, errors.New("token is not a refresh token")
	}

	// Check if refresh token exists and is valid in database
	storedToken, err := s.refreshTokenRepo.FindByToken(refreshTokenString)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("refresh token not found")
		}
		return nil, err
	}

	if !storedToken.IsValid() {
		return nil, errors.New("refresh token is expired or revoked")
	}

	// Get user
	user, err := s.userRepo.FindByID(claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Check if user is still active
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Generate new token pair
	tokenPair, err := s.jwtService.GenerateTokenPair(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Revoke old refresh token
	if err := s.refreshTokenRepo.RevokeToken(refreshTokenString); err != nil {
		return nil, fmt.Errorf("failed to revoke old token: %w", err)
	}

	// Store new refresh token
	newRefreshToken := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(tokenPair.RefreshToken),
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshTokenExpiry),
	}
	if err := s.refreshTokenRepo.Create(newRefreshToken); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return tokenPair, nil
}

// Logout revokes all refresh tokens for a user
func (s *AuthService) Logout(ctx context.Context, userID uuid.UUID) error {
	return s.refreshTokenRepo.RevokeAllUserTokens(userID)
}

// SendLoginOTP sends OTP for passwordless login via email
func (s *AuthService) SendLoginOTP(ctx context.Context, email string) error {
	// Check if user exists
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	// Check if user is active
	if !user.IsActive {
		return errors.New("account is deactivated")
	}

	// Delete old unverified OTPs
	s.verifyRepo.DeleteOldEmailVerifications(email)

	// Generate OTP
	otp, err := utils.GenerateOTP()
	if err != nil {
		return fmt.Errorf("failed to generate OTP: %w", err)
	}

	// Create verification record
	verification := &models.EmailVerification{
		Email:     email,
		OTPCode:   otp,
		ExpiresAt: time.Now().Add(time.Duration(s.cfg.OTP.ExpiryMinutes) * time.Minute),
	}

	if err := s.verifyRepo.CreateEmailVerification(verification); err != nil {
		return fmt.Errorf("failed to create verification: %w", err)
	}

	// Send email with OTP
	if err := s.emailService.SendOTP(ctx, email, otp, "login"); err != nil {
		fmt.Printf("Failed to send email OTP: %v\n", err)
		fmt.Printf("Login OTP for %s: %s\n", email, otp)
		return nil
	}

	// Also print to console for development
	if s.cfg.Server.Env == "development" {
		fmt.Printf("Login OTP for %s: %s\n", email, otp)
	}

	return nil
}

// LoginWithEmailOTP authenticates user with email and OTP
func (s *AuthService) LoginWithEmailOTP(ctx context.Context, email, otpCode string) (*models.User, *TokenPair, error) {
	// Verify OTP
	if err := s.VerifyEmailOTP(ctx, email, otpCode); err != nil {
		return nil, nil, err
	}

	// Get user
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrUserNotFound
		}
		return nil, nil, err
	}

	// Check if user is active
	if !user.IsActive {
		return nil, nil, errors.New("account is deactivated")
	}

	// Update last login
	now := time.Now()
	user.LastLogin = &now
	if err := s.userRepo.Update(user); err != nil {
		return nil, nil, err
	}

	// Generate token pair
	tokenPair, err := s.jwtService.GenerateTokenPair(user)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Store refresh token
	refreshToken := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(tokenPair.RefreshToken),
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshTokenExpiry),
	}
	if err := s.refreshTokenRepo.Create(refreshToken); err != nil {
		return nil, nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return user, tokenPair, nil
}

// SendPhoneLoginOTP sends OTP for passwordless login via SMS
func (s *AuthService) SendPhoneLoginOTP(ctx context.Context, phone string) error {
	// Check if user exists
	user, err := s.userRepo.FindByPhone(phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	// Check if user is active
	if !user.IsActive {
		return errors.New("account is deactivated")
	}

	// Delete old unverified OTPs
	s.verifyRepo.DeleteOldPhoneVerifications(phone)

	// Generate OTP
	otp, err := utils.GenerateOTP()
	if err != nil {
		return fmt.Errorf("failed to generate OTP: %w", err)
	}

	// Create verification record
	verification := &models.PhoneVerification{
		Phone:     phone,
		OTPCode:   otp,
		ExpiresAt: time.Now().Add(time.Duration(s.cfg.OTP.ExpiryMinutes) * time.Minute),
	}

	if err := s.verifyRepo.CreatePhoneVerification(verification); err != nil {
		return fmt.Errorf("failed to create verification: %w", err)
	}

	// Send SMS with OTP
	if err := s.smsService.SendLoginOTP(ctx, phone, otp); err != nil {
		return fmt.Errorf("failed to send SMS: %w", err)
	}

	return nil
}

// LoginWithPhoneOTP authenticates user with phone and OTP
func (s *AuthService) LoginWithPhoneOTP(ctx context.Context, phone, otpCode string) (*models.User, *TokenPair, error) {
	// Verify OTP
	if err := s.VerifyPhoneOTP(ctx, phone, otpCode); err != nil {
		return nil, nil, err
	}

	// Get user
	user, err := s.userRepo.FindByPhone(phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrUserNotFound
		}
		return nil, nil, err
	}

	// Check if user is active
	if !user.IsActive {
		return nil, nil, errors.New("account is deactivated")
	}

	// Update last login
	now := time.Now()
	user.LastLogin = &now
	if err := s.userRepo.Update(user); err != nil {
		return nil, nil, err
	}

	// Generate token pair
	tokenPair, err := s.jwtService.GenerateTokenPair(user)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Store refresh token
	refreshToken := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(tokenPair.RefreshToken),
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshTokenExpiry),
	}
	if err := s.refreshTokenRepo.Create(refreshToken); err != nil {
		return nil, nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return user, tokenPair, nil
}

// LogoutWithToken logs out user and blacklists the access token
func (s *AuthService) LogoutWithToken(ctx context.Context, userID uuid.UUID, accessToken string) error {
	// Revoke all refresh tokens
	if err := s.refreshTokenRepo.RevokeAllUserTokens(userID); err != nil {
		return err
	}

	// Blacklist the access token
	claims, err := s.jwtService.ValidateToken(accessToken)
	if err != nil {
		// Token might be invalid, but still revoke refresh tokens
		return nil
	}

	blacklist := &models.TokenBlacklist{
		TokenHash: utils.HashToken(accessToken),
		UserID:    userID,
		ExpiresAt: time.Unix(claims.ExpiresAt.Unix(), 0),
		Reason:    "logout",
	}

	return s.blacklistRepo.Add(blacklist)
}

// IsTokenBlacklisted checks if a token is blacklisted
func (s *AuthService) IsTokenBlacklisted(token string) (bool, error) {
	return s.blacklistRepo.IsBlacklisted(token)
}
