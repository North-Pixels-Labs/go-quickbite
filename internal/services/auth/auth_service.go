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
	cfg          *config.Config
	userRepo     *repositories.UserRepository
	verifyRepo   *repositories.VerificationRepository
	jwtService   *JWTService
	smsService   *notification.SMSService
	emailService *notification.EmailService
}

func NewAuthService(
	cfg *config.Config,
	userRepo *repositories.UserRepository,
	verifyRepo *repositories.VerificationRepository,
	jwtService *JWTService,
	smsService *notification.SMSService,
	emailService *notification.EmailService,
) *AuthService {
	return &AuthService{
		cfg:          cfg,
		userRepo:     userRepo,
		verifyRepo:   verifyRepo,
		jwtService:   jwtService,
		smsService:   smsService,
		emailService: emailService,
	}
}

// RegisterRequest represents registration data
type RegisterRequest struct {
	Email    string          `json:"email" binding:"required,email"`
	Phone    string          `json:"phone" binding:"required"`
	Password *string         `json:"password,omitempty"`
	UserType models.UserType `json:"user_type" binding:"required"`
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
func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) (*models.User, string, error) {
	// Check if email is verified
	emailVerification, err := s.verifyRepo.FindLatestEmailVerification(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", errors.New("email verification not found. Please request and verify OTP first")
		}
		return nil, "", fmt.Errorf("failed to check email verification: %w", err)
	}
	if !emailVerification.IsVerified() {
		return nil, "", errors.New("email not verified. Please verify your email OTP first")
	}

	// Check if phone is verified
	phoneVerification, err := s.verifyRepo.FindLatestPhoneVerification(req.Phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", errors.New("phone verification not found. Please request and verify OTP first")
		}
		return nil, "", fmt.Errorf("failed to check phone verification: %w", err)
	}
	if !phoneVerification.IsVerified() {
		return nil, "", errors.New("phone not verified. Please verify your phone OTP first")
	}

	// Check if user already exists
	if _, err := s.userRepo.FindByEmail(req.Email); err == nil {
		return nil, "", ErrUserExists
	}

	// Hash password if provided
	var passwordHash *string
	if req.Password != nil && *req.Password != "" {
		hash, err := utils.HashPassword(*req.Password)
		if err != nil {
			return nil, "", fmt.Errorf("failed to hash password: %w", err)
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
		return nil, "", fmt.Errorf("failed to create user: %w", err)
	}

	// Create user profile
	profile := &models.UserProfile{
		UserID: user.ID,
	}
	if err := s.userRepo.CreateProfile(profile); err != nil {
		return nil, "", fmt.Errorf("failed to create profile: %w", err)
	}

	// Generate JWT token
	token, err := s.jwtService.GenerateToken(user)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return user, token, nil
}

// Login authenticates a user
func (s *AuthService) Login(ctx context.Context, email, password string) (*models.User, string, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}

	// Check if user is active
	if !user.IsActive {
		return nil, "", errors.New("account is deactivated")
	}

	// Verify password
	if user.PasswordHash == nil || !utils.CheckPassword(password, *user.PasswordHash) {
		return nil, "", ErrInvalidCredentials
	}

	// Update last login
	now := time.Now()
	user.LastLogin = &now
	if err := s.userRepo.Update(user); err != nil {
		return nil, "", err
	}

	// Generate JWT token
	token, err := s.jwtService.GenerateToken(user)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return user, token, nil
}
