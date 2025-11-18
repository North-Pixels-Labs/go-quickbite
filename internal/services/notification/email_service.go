package notification

import (
    "context"
    "fmt"
    "strconv"
    "sync"
    "time"

    "github.com/North-Pixels-Labs/quick-bite/internal/config"
    "github.com/sendgrid/sendgrid-go"
    "github.com/sendgrid/sendgrid-go/helpers/mail"
    "gopkg.in/gomail.v2"
)

type EmailService struct {
    cfg      *config.Config
    provider string
    mu       sync.Mutex
    lastSent map[string]time.Time
}

func NewEmailService(cfg *config.Config) *EmailService {
    return &EmailService{
        cfg:      cfg,
        provider: cfg.Email.Provider,
        lastSent: make(map[string]time.Time),
    }
}

// SendEmail sends an email using the configured provider
func (s *EmailService) SendEmail(ctx context.Context, to, subject, htmlBody, textBody string) error {
    // Basic send without debounce
    switch s.provider {
    case "smtp":
        return s.sendViaSMTP(to, subject, htmlBody, textBody)
    case "sendgrid":
        return s.sendViaSendGrid(to, subject, htmlBody, textBody)
    default:
        return fmt.Errorf("unsupported email provider: %s", s.provider)
    }
}

func (s *EmailService) SendEmailDebounced(ctx context.Context, to, subject, htmlBody, textBody string, window time.Duration) error {
    s.mu.Lock()
    last, ok := s.lastSent[to]
    now := time.Now()
    if ok && now.Sub(last) < window {
        s.mu.Unlock()
        return nil
    }
    s.lastSent[to] = now
    s.mu.Unlock()
    return s.SendEmail(ctx, to, subject, htmlBody, textBody)
}

// sendViaSMTP sends email using SMTP
func (s *EmailService) sendViaSMTP(to, subject, htmlBody, textBody string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", s.cfg.Email.From)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)

	// Set both HTML and plain text body
	if htmlBody != "" {
		m.SetBody("text/html", htmlBody)
		if textBody != "" {
			m.AddAlternative("text/plain", textBody)
		}
	} else {
		m.SetBody("text/plain", textBody)
	}

	port, err := strconv.Atoi(s.cfg.Email.SMTPPort)
	if err != nil {
		return fmt.Errorf("invalid SMTP port: %w", err)
	}

	d := gomail.NewDialer(
		s.cfg.Email.SMTPHost,
		port,
		s.cfg.Email.SMTPUsername,
		s.cfg.Email.SMTPPassword,
	)

	// Port 465 uses implicit SSL, port 587 uses STARTTLS
	if port == 465 {
		d.SSL = true
	} else {
		d.SSL = false
	}

	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send email via SMTP: %w", err)
	}

	return nil
}

// sendViaSendGrid sends email using SendGrid API
func (s *EmailService) sendViaSendGrid(to, subject, htmlBody, textBody string) error {
	from := mail.NewEmail("QuickBite", s.cfg.Email.From)
	toEmail := mail.NewEmail("", to)

	var content *mail.Content
	if htmlBody != "" {
		content = mail.NewContent("text/html", htmlBody)
	} else {
		content = mail.NewContent("text/plain", textBody)
	}

	message := mail.NewV3MailInit(from, subject, toEmail, content)

	client := sendgrid.NewSendClient(s.cfg.Email.SendGridKey)
	response, err := client.Send(message)
	if err != nil {
		return fmt.Errorf("failed to send email via SendGrid: %w", err)
	}

	if response.StatusCode >= 400 {
		return fmt.Errorf("SendGrid error: status code %d, body: %s", response.StatusCode, response.Body)
	}

	return nil
}

// SendOTP sends an OTP email
func (s *EmailService) SendOTP(ctx context.Context, to, otp, purpose string) error {
	subject := "Your QuickBite Verification Code"

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #FF6B35; color: white; padding: 20px; text-align: center; border-radius: 5px 5px 0 0; }
        .content { background-color: #f9f9f9; padding: 30px; border-radius: 0 0 5px 5px; }
        .otp-code { font-size: 32px; font-weight: bold; color: #FF6B35; text-align: center; padding: 20px; background-color: white; border-radius: 5px; margin: 20px 0; letter-spacing: 5px; }
        .footer { text-align: center; margin-top: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🍔 QuickBite</h1>
        </div>
        <div class="content">
            <h2>Verification Code</h2>
            <p>Hello,</p>
            <p>Your verification code for %s is:</p>
            <div class="otp-code">%s</div>
            <p><strong>This code will expire in 10 minutes.</strong></p>
            <p>If you didn't request this code, please ignore this email.</p>
            <p>For security reasons, never share this code with anyone.</p>
        </div>
        <div class="footer">
            <p>© 2024 QuickBite. All rights reserved.</p>
            <p>This is an automated email, please do not reply.</p>
        </div>
    </div>
</body>
</html>
`, purpose, otp)

	textBody := fmt.Sprintf(`
QuickBite Verification Code

Your verification code for %s is: %s

This code will expire in 10 minutes.

If you didn't request this code, please ignore this email.
For security reasons, never share this code with anyone.

© 2024 QuickBite. All rights reserved.
`, purpose, otp)

	return s.SendEmail(ctx, to, subject, htmlBody, textBody)
}

// SendWelcomeEmail sends a welcome email to new users
func (s *EmailService) SendWelcomeEmail(ctx context.Context, to, firstName string) error {
	subject := "Welcome to QuickBite! 🎉"

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #FF6B35; color: white; padding: 20px; text-align: center; border-radius: 5px 5px 0 0; }
        .content { background-color: #f9f9f9; padding: 30px; border-radius: 0 0 5px 5px; }
        .button { display: inline-block; padding: 12px 30px; background-color: #FF6B35; color: white; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🍔 Welcome to QuickBite!</h1>
        </div>
        <div class="content">
            <h2>Hi %s! 👋</h2>
            <p>Thank you for joining QuickBite - Ghana's favorite food delivery platform!</p>
            <p>We're excited to have you on board. Here's what you can do:</p>
            <ul>
                <li>🍕 Browse hundreds of restaurants</li>
                <li>🚀 Get fast delivery to your doorstep</li>
                <li>💳 Pay easily with mobile money or card</li>
                <li>⭐ Rate and review your orders</li>
            </ul>
            <p>Ready to order your first meal?</p>
            <a href="http://localhost:3000" class="button">Start Ordering</a>
        </div>
        <div class="footer">
            <p>© 2024 QuickBite. All rights reserved.</p>
            <p>Need help? Contact us at support@quickbite.com</p>
        </div>
    </div>
</body>
</html>
`, firstName)

	textBody := fmt.Sprintf(`
Welcome to QuickBite!

Hi %s!

Thank you for joining QuickBite - Ghana's favorite food delivery platform!

We're excited to have you on board. Here's what you can do:
- Browse hundreds of restaurants
- Get fast delivery to your doorstep
- Pay easily with mobile money or card
- Rate and review your orders

Ready to order your first meal? Visit http://localhost:3000

© 2024 QuickBite. All rights reserved.
Need help? Contact us at support@quickbite.com
`, firstName)

    return s.SendEmailDebounced(ctx, to, subject, htmlBody, textBody, 30*time.Second)
}

// SendPasswordResetEmail sends a password reset email
func (s *EmailService) SendPasswordResetEmail(ctx context.Context, to, otp string) error {
	subject := "Reset Your QuickBite Password"

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #FF6B35; color: white; padding: 20px; text-align: center; border-radius: 5px 5px 0 0; }
        .content { background-color: #f9f9f9; padding: 30px; border-radius: 0 0 5px 5px; }
        .otp-code { font-size: 32px; font-weight: bold; color: #FF6B35; text-align: center; padding: 20px; background-color: white; border-radius: 5px; margin: 20px 0; letter-spacing: 5px; }
        .warning { background-color: #fff3cd; border-left: 4px solid #ffc107; padding: 15px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔒 Password Reset</h1>
        </div>
        <div class="content">
            <h2>Reset Your Password</h2>
            <p>We received a request to reset your QuickBite password.</p>
            <p>Your password reset code is:</p>
            <div class="otp-code">%s</div>
            <p><strong>This code will expire in 10 minutes.</strong></p>
            <div class="warning">
                <strong>⚠️ Security Notice:</strong><br>
                If you didn't request this password reset, please ignore this email and secure your account immediately.
            </div>
        </div>
        <div class="footer">
            <p>© 2024 QuickBite. All rights reserved.</p>
            <p>This is an automated email, please do not reply.</p>
        </div>
    </div>
</body>
</html>
`, otp)

	textBody := fmt.Sprintf(`
QuickBite Password Reset

We received a request to reset your QuickBite password.

Your password reset code is: %s

This code will expire in 10 minutes.

⚠️ Security Notice:
If you didn't request this password reset, please ignore this email and secure your account immediately.

© 2024 QuickBite. All rights reserved.
`, otp)

    return s.SendEmailDebounced(ctx, to, subject, htmlBody, textBody, 30*time.Second)
}

func (s *EmailService) SendOrderStatusEmail(ctx context.Context, to, orderNumber, status string) error {
    subject := fmt.Sprintf("Order #%s status update", orderNumber)
    htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body>
  <h2>Order Update</h2>
  <p>Your QuickBite order <strong>#%s</strong> status: <strong>%s</strong>.</p>
  <p>Open the app to view live updates.</p>
  <p>© QuickBite</p>
</body>
</html>
`, orderNumber, status)
    textBody := fmt.Sprintf("Your QuickBite order #%s status: %s\nOpen the app for details.", orderNumber, status)
    return s.SendEmailDebounced(ctx, to, subject, htmlBody, textBody, 30*time.Second)
}

// SendOrderConfirmation sends order confirmation email
func (s *EmailService) SendOrderConfirmation(ctx context.Context, to, orderNumber string) error {
	subject := fmt.Sprintf("Order Confirmed - #%s", orderNumber)

	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #28a745; color: white; padding: 20px; text-align: center; border-radius: 5px 5px 0 0; }
        .content { background-color: #f9f9f9; padding: 30px; border-radius: 0 0 5px 5px; }
        .order-number { font-size: 24px; font-weight: bold; color: #28a745; text-align: center; padding: 15px; background-color: white; border-radius: 5px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>✅ Order Confirmed!</h1>
        </div>
        <div class="content">
            <h2>Thank you for your order!</h2>
            <p>Your order has been confirmed and is being prepared.</p>
            <div class="order-number">Order #%s</div>
            <p>You can track your order status in the QuickBite app.</p>
            <p>We'll notify you when your order is ready for delivery.</p>
        </div>
        <div class="footer">
            <p>© 2024 QuickBite. All rights reserved.</p>
            <p>Questions? Contact us at support@quickbite.com</p>
        </div>
    </div>
</body>
</html>
`, orderNumber)

	textBody := fmt.Sprintf(`
Order Confirmed!

Thank you for your order!

Your order has been confirmed and is being prepared.

Order #%s

You can track your order status in the QuickBite app.
We'll notify you when your order is ready for delivery.

© 2024 QuickBite. All rights reserved.
Questions? Contact us at support@quickbite.com
`, orderNumber)

	return s.SendEmail(ctx, to, subject, htmlBody, textBody)
}
