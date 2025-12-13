# Email Setup Guide for QuickBite

QuickBite supports two email providers: **SMTP** (recommended for development) and **SendGrid** (recommended for production).

## Option 1: SMTP (Gmail, Outlook, etc.)

### Gmail Setup (Recommended for Development)

1. **Enable 2-Factor Authentication**
   - Go to your Google Account settings
   - Navigate to Security
   - Enable 2-Step Verification

2. **Generate App Password**
   - Go to https://myaccount.google.com/apppasswords
   - Select "Mail" and your device
   - Click "Generate"
   - Copy the 16-character password

3. **Update .env file**
   ```env
   EMAIL_PROVIDER=smtp
   EMAIL_FROM=your-email@gmail.com
   SMTP_HOST=smtp.gmail.com
   SMTP_PORT=465
   SMTP_USERNAME=your-email@gmail.com
   SMTP_PASSWORD=your-16-char-app-password
   ```
   
   **Note:** Use port 465 (SSL) for better reliability. Port 587 (STARTTLS) also works but may have connection issues.

### Outlook/Hotmail Setup

1. **Update .env file**
   ```env
   EMAIL_PROVIDER=smtp
   EMAIL_FROM=your-email@outlook.com
   SMTP_HOST=smtp-mail.outlook.com
   SMTP_PORT=587
   SMTP_USERNAME=your-email@outlook.com
   SMTP_PASSWORD=your-password
   ```

### Custom SMTP Server

For other email providers, update these settings:

```env
EMAIL_PROVIDER=smtp
EMAIL_FROM=noreply@yourdomain.com
SMTP_HOST=smtp.yourdomain.com
SMTP_PORT=587
SMTP_USERNAME=your-username
SMTP_PASSWORD=your-password
```

**Common SMTP Ports:**
- `465` - SSL/TLS (recommended - most reliable)
- `587` - STARTTLS (alternative, may have connection issues)
- `25` - Plain (not recommended, insecure)

---

## Option 2: SendGrid (Production)

### Setup Steps

1. **Create SendGrid Account**
   - Go to https://sendgrid.com
   - Sign up for a free account (100 emails/day)

2. **Create API Key**
   - Navigate to Settings → API Keys
   - Click "Create API Key"
   - Choose "Full Access" or "Restricted Access" (Mail Send only)
   - Copy the API key (you won't see it again!)

3. **Verify Sender Identity**
   - Go to Settings → Sender Authentication
   - Verify a single sender email OR
   - Authenticate your domain (recommended for production)

4. **Update .env file**
   ```env
   EMAIL_PROVIDER=sendgrid
   EMAIL_FROM=noreply@yourdomain.com
   SENDGRID_API_KEY=SG.xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
   ```

---

## Email Templates

QuickBite includes pre-designed HTML email templates for:

### 1. OTP Verification
- Beautiful branded design
- Large, easy-to-read OTP code
- Security warnings
- Expiry information

### 2. Welcome Email
- Sent after successful registration
- Platform features overview
- Call-to-action button
- Support contact info

### 3. Password Reset
- Security-focused design
- Clear instructions
- Warning for unauthorized requests

### 4. Order Confirmation
- Order number display
- Tracking information
- Support contact

---

## Testing Email Delivery

### Test SMTP Connection

```bash
# Start your server
go run cmd/main.go

# Send test email OTP via Postman
POST http://localhost:8080/api/v1/auth/email/send-otp
{
  "email": "your-test-email@gmail.com"
}
```

### Check Email Delivery

1. **Check Inbox** - Email should arrive within seconds
2. **Check Spam** - First emails might go to spam
3. **Check Console** - OTP is also printed to console in development mode

### Troubleshooting

**Email not received?**
- Check spam/junk folder
- Verify SMTP credentials in `.env`
- Check console for error messages
- Ensure 2FA and app password are set up (Gmail)

**"Authentication failed" error?**
- Double-check SMTP username and password
- For Gmail, use app password, not regular password
- Verify SMTP host and port are correct

**"Connection refused" or "EOF" error?**
- **Try port 465 first** (most reliable for Gmail)
- If 465 doesn't work, try port 587
- Verify firewall isn't blocking SMTP
- Check if your ISP blocks SMTP ports
- Try from a different network (some networks block SMTP)

---

## Email Service Features

### Automatic Fallback
If email sending fails, the OTP is still printed to console so development isn't blocked.

### Provider Switching
Switch between SMTP and SendGrid by changing `EMAIL_PROVIDER` in `.env`:

```env
# Use SMTP
EMAIL_PROVIDER=smtp

# Use SendGrid
EMAIL_PROVIDER=sendgrid
```

### HTML + Plain Text
All emails include both HTML and plain text versions for maximum compatibility.

### Development Mode
In development, OTPs are printed to console even when emails are sent successfully.

---

## Production Recommendations

### For Production Use:

1. **Use SendGrid or Professional SMTP**
   - More reliable delivery
   - Better reputation management
   - Detailed analytics
   - Higher sending limits

2. **Authenticate Your Domain**
   - Set up SPF, DKIM, and DMARC records
   - Improves deliverability
   - Reduces spam classification

3. **Monitor Delivery**
   - Track bounce rates
   - Monitor spam complaints
   - Set up webhooks for delivery events

4. **Rate Limiting**
   - Implement rate limits for OTP requests
   - Prevent abuse and spam

5. **Email Verification**
   - Verify email addresses before sending
   - Use email validation service
   - Maintain clean email list

---

## Email Sending Limits

### Gmail SMTP
- **Free**: 500 emails/day
- **Google Workspace**: 2,000 emails/day

### SendGrid
- **Free**: 100 emails/day
- **Essentials**: $19.95/month for 50,000 emails
- **Pro**: $89.95/month for 100,000 emails

### Recommendations
- **Development**: Gmail SMTP (free, easy setup)
- **Small Production**: SendGrid Free (100/day)
- **Production**: SendGrid Paid or dedicated SMTP service

---

## Security Best Practices

1. **Never commit credentials**
   - Keep `.env` in `.gitignore`
   - Use environment variables in production
   - Rotate API keys regularly

2. **Use App Passwords**
   - Never use your main email password
   - Generate app-specific passwords
   - Revoke unused app passwords

3. **Secure SMTP Connection**
   - Always use TLS/SSL (port 587 or 465)
   - Never use plain text (port 25)

4. **Rate Limiting**
   - Limit OTP requests per email
   - Implement cooldown periods
   - Block suspicious activity

---

## Support

### Common Issues

**Gmail "Less secure app access"**
- This setting is deprecated
- Use App Passwords instead (requires 2FA)

**SendGrid "Sender not verified"**
- Verify your sender email in SendGrid dashboard
- Or authenticate your domain

**Emails going to spam**
- Authenticate your domain (SPF, DKIM, DMARC)
- Warm up your sending reputation gradually
- Avoid spam trigger words in subject/body

### Need Help?

- Check error messages in console
- Review SMTP/SendGrid documentation
- Test with a different email provider
- Contact support@quickbite.com

---

## Quick Start Checklist

- [ ] Choose email provider (SMTP or SendGrid)
- [ ] Set up credentials (App Password or API Key)
- [ ] Update `.env` file with configuration
- [ ] Test email sending via Postman
- [ ] Check inbox (and spam folder)
- [ ] Verify OTP code works
- [ ] Ready to go! 🚀
