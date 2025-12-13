# SMTP Troubleshooting Guide

## Port 587 vs Port 465 Issue

### The Problem
You're seeing this error:
```
Failed to send email OTP: failed to send email via SMTP: EOF
```

This happens because:
- Port **587** uses STARTTLS (upgrade from plain to encrypted)
- Port **465** uses implicit SSL/TLS (encrypted from start)
- Some networks/ISPs have issues with port 587

### The Solution

**Option 1: Use Port 465 (Recommended)**

Update your `.env` file:
```env
SMTP_PORT=465
```

This is now the default and works more reliably.

**Option 2: Keep Port 587**

If you must use 587, ensure:
- Your network allows STARTTLS
- No firewall blocking the port
- ISP doesn't restrict SMTP

---

## Gmail SMTP Configuration

### Working Configuration (Port 465)
```env
EMAIL_PROVIDER=smtp
EMAIL_FROM=your-email@gmail.com
SMTP_HOST=smtp.gmail.com
SMTP_PORT=465
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
```

### Alternative Configuration (Port 587)
```env
EMAIL_PROVIDER=smtp
EMAIL_FROM=your-email@gmail.com
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
```

---

## Common SMTP Errors

### 1. EOF Error
```
failed to send email via SMTP: EOF
```

**Causes:**
- Wrong port (587 when 465 is needed)
- Network blocking SMTP
- Firewall interference

**Solutions:**
1. Change to port 465
2. Try from different network
3. Check firewall settings
4. Verify ISP doesn't block SMTP

### 2. Authentication Failed
```
failed to send email via SMTP: 535 Authentication failed
```

**Causes:**
- Wrong username/password
- Using regular password instead of app password
- 2FA not enabled

**Solutions:**
1. Enable 2FA on Gmail
2. Generate app password
3. Use app password in `.env`
4. Double-check username is full email

### 3. Connection Timeout
```
failed to send email via SMTP: dial tcp: i/o timeout
```

**Causes:**
- Firewall blocking port
- ISP blocking SMTP
- Wrong SMTP host

**Solutions:**
1. Check firewall allows port 465/587
2. Try from different network
3. Verify SMTP_HOST is correct
4. Contact ISP about SMTP restrictions

### 4. TLS Handshake Failed
```
failed to send email via SMTP: tls: handshake failure
```

**Causes:**
- SSL/TLS version mismatch
- Certificate issues

**Solutions:**
1. Switch between port 465 and 587
2. Update Go to latest version
3. Check system time is correct

---

## Testing SMTP Connection

### Quick Test Script

Create `test_smtp.go`:
```go
package main

import (
	"fmt"
	"gopkg.in/gomail.v2"
)

func main() {
	m := gomail.NewMessage()
	m.SetHeader("From", "your-email@gmail.com")
	m.SetHeader("To", "your-email@gmail.com")
	m.SetHeader("Subject", "Test Email")
	m.SetBody("text/plain", "This is a test email from QuickBite")

	// Try port 465 first
	d := gomail.NewDialer("smtp.gmail.com", 465, "your-email@gmail.com", "your-app-password")
	d.SSL = true

	if err := d.DialAndSend(m); err != nil {
		fmt.Printf("Port 465 failed: %v\n", err)
		
		// Try port 587
		d2 := gomail.NewDialer("smtp.gmail.com", 587, "your-email@gmail.com", "your-app-password")
		d2.SSL = false
		
		if err := d2.DialAndSend(m); err != nil {
			fmt.Printf("Port 587 failed: %v\n", err)
		} else {
			fmt.Println("Port 587 works! Update .env to use SMTP_PORT=587")
		}
	} else {
		fmt.Println("Port 465 works! (Already configured)")
	}
}
```

Run:
```bash
go run test_smtp.go
```

---

## Port Comparison

| Feature | Port 465 | Port 587 |
|---------|----------|----------|
| **Encryption** | Implicit SSL/TLS | STARTTLS |
| **Reliability** | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |
| **Gmail Support** | ✅ Yes | ✅ Yes |
| **Network Issues** | Rare | Common |
| **Firewall Friendly** | Better | Worse |
| **Recommended** | ✅ Yes | Alternative |

---

## Network-Specific Issues

### Corporate Networks
- Often block port 587
- May allow port 465
- Contact IT department

### Home Networks
- Usually allow both ports
- Check router firewall
- ISP may block SMTP

### Mobile Hotspot
- Usually works fine
- Good for testing
- May have data limits

### Public WiFi
- Often blocks SMTP entirely
- Use mobile data instead
- Or use SendGrid

---

## Alternative: Use SendGrid

If SMTP continues to fail, switch to SendGrid:

```env
EMAIL_PROVIDER=sendgrid
SENDGRID_API_KEY=your-api-key
```

**Advantages:**
- No port issues
- Better deliverability
- Detailed analytics
- No network restrictions

**Setup:** See [Email Setup Guide](email-setup-guide.md)

---

## Current Behavior

The QuickBite email service now:
1. ✅ Automatically handles port 465 (SSL) and 587 (STARTTLS)
2. ✅ Falls back to console logging if email fails
3. ✅ Prints OTP to console in development mode
4. ✅ Continues working even if email fails

So even if email doesn't work, you can still:
- See OTP in console
- Complete registration flow
- Test the API
- Fix email later

---

## Quick Fix Checklist

- [ ] Change `SMTP_PORT=465` in `.env`
- [ ] Restart your server
- [ ] Test email OTP endpoint
- [ ] Check console for OTP (fallback)
- [ ] If still fails, try port 587
- [ ] If both fail, use SendGrid
- [ ] Or continue with console OTPs

---

## Need More Help?

1. Check server console for detailed error
2. Try test script above
3. Test from different network
4. Switch to SendGrid
5. Contact support@quickbite.com
