package notification

import (
    "context"
    "fmt"
    "sync"
    "time"

    "github.com/North-Pixels-Labs/quick-bite/internal/config"
    "github.com/North-Pixels-Labs/quick-bite/internal/sms"
)

type SMSService struct {
    provider *sms.ArkeselProvider
    mu       sync.Mutex
    lastSent map[string]time.Time
}

func NewSMSService(cfg *config.Config) *SMSService {
    provider := sms.NewArkeselProvider(cfg.SMS.APIKey, cfg.SMS.SenderID)
    return &SMSService{
        provider: provider,
        lastSent: make(map[string]time.Time),
    }
}

// SendOTP sends an OTP code via SMS
func (s *SMSService) SendOTP(ctx context.Context, phone, otp string) error {
	return s.provider.SendOTP(ctx, phone, otp, "QuickBite")
}

// SendRegistrationOTP sends a registration OTP via SMS
func (s *SMSService) SendRegistrationOTP(ctx context.Context, phone, otp string) error {
	return s.provider.SendOTPWithPurpose(ctx, phone, otp, "registration", "QuickBite")
}

// SendLoginOTP sends a login OTP via SMS
func (s *SMSService) SendLoginOTP(ctx context.Context, phone, otp string) error {
	return s.provider.SendOTPWithPurpose(ctx, phone, otp, "login", "QuickBite")
}

// SendVerificationOTP sends a verification OTP via SMS
func (s *SMSService) SendVerificationOTP(ctx context.Context, phone, otp string) error {
	return s.provider.SendOTPWithPurpose(ctx, phone, otp, "verification", "QuickBite")
}

// SendPasswordResetOTP sends a password reset OTP via SMS
func (s *SMSService) SendPasswordResetOTP(ctx context.Context, phone, otp string) error {
	return s.provider.SendPasswordResetOTP(ctx, phone, otp, "QuickBite")
}

// SendCustomMessage sends a custom SMS message
func (s *SMSService) SendCustomMessage(ctx context.Context, phone, message string) error {
    return s.provider.SendSMS(ctx, phone, message)
}

func (s *SMSService) SendCustomMessageDebounced(ctx context.Context, phone, message string, window time.Duration) error {
    s.mu.Lock()
    last, ok := s.lastSent[phone]
    now := time.Now()
    if ok && now.Sub(last) < window {
        s.mu.Unlock()
        return nil
    }
    s.lastSent[phone] = now
    s.mu.Unlock()
    return s.provider.SendSMS(ctx, phone, message)
}

// GetBalance retrieves the SMS account balance
func (s *SMSService) GetBalance(ctx context.Context) (*sms.BalanceInfo, error) {
	return s.provider.GetBalance(ctx)
}

// SendOrderNotification sends order status update via SMS
func (s *SMSService) SendOrderNotification(ctx context.Context, phone, orderNumber, status string) error {
    var message string
    switch status {
    case "confirmed":
        message = fmt.Sprintf("Your QuickBite order #%s has been confirmed and is being prepared. Track your order in the app.", orderNumber)
	case "ready":
		message = fmt.Sprintf("Your QuickBite order #%s is ready for pickup! A rider will be assigned shortly.", orderNumber)
	case "picked_up":
		message = fmt.Sprintf("Your QuickBite order #%s has been picked up and is on the way to you!", orderNumber)
	case "delivered":
		message = fmt.Sprintf("Your QuickBite order #%s has been delivered. Enjoy your meal! 🍽️", orderNumber)
	default:
		message = fmt.Sprintf("Your QuickBite order #%s status: %s", orderNumber, status)
    }
    return s.SendCustomMessageDebounced(ctx, phone, message, 30*time.Second)
}
