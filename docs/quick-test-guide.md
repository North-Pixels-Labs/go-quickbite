# Quick Test Guide - QuickBite Registration

## Complete Registration Flow (Step by Step)

### Prerequisites
1. Server running: `go run cmd/main.go`
2. PostgreSQL database created and running
3. Postman collection imported

---

## Step 1: Send Email OTP

**Request:**
```http
POST http://localhost:8080/api/v1/auth/email/send-otp
Content-Type: application/json

{
  "email": "atarqiudeen@gmail.com"
}
```

**Expected Response:**
```json
{
  "success": true,
  "message": "OTP sent to email successfully"
}
```

**Action:** 
- Check your email inbox for the OTP code
- OR check the console/terminal where the server is running
- Copy the 6-digit OTP code

---

## Step 2: Verify Email OTP

**Request:**
```http
POST http://localhost:8080/api/v1/auth/email/verify-otp
Content-Type: application/json

{
  "email": "atarqiudeen@gmail.com",
  "otp": "123456"
}
```
*Replace `123456` with the actual OTP from email/console*

**Expected Response:**
```json
{
  "success": true,
  "message": "Email verified successfully"
}
```

---

## Step 3: Send Phone OTP

**Request:**
```http
POST http://localhost:8080/api/v1/auth/phone/send-otp
Content-Type: application/json

{
  "phone": "0241234567"
}
```

**Expected Response:**
```json
{
  "success": true,
  "message": "OTP sent to phone successfully"
}
```

**Action:**
- Check your phone for SMS (if Arkesel is configured)
- OR check console/terminal for the OTP
- Copy the 6-digit OTP code

---

## Step 4: Verify Phone OTP

**Request:**
```http
POST http://localhost:8080/api/v1/auth/phone/verify-otp
Content-Type: application/json

{
  "phone": "0241234567",
  "otp": "654321"
}
```
*Replace `654321` with the actual OTP from SMS/console*

**Expected Response:**
```json
{
  "success": true,
  "message": "Phone verified successfully"
}
```

---

## Step 5: Register User

**Now you can register!**

**Request:**
```http
POST http://localhost:8080/api/v1/auth/register
Content-Type: application/json

{
  "email": "atarqiudeen@gmail.com",
  "phone": "0241234567",
  "password": "SecurePassword123",
  "user_type": "customer"
}
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Registration successful",
  "data": {
    "user": {
      "id": "uuid-here",
      "email": "atarqiudeen@gmail.com",
      "phone": "0241234567",
      "user_type": "customer",
      "is_active": true,
      "is_verified": true,
      "created_at": "2024-11-03T19:30:00Z"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

**Success!** Your JWT token is automatically saved in Postman collection variables.

---

## Step 6: Login (Optional)

Test login with your new account:

**Request:**
```http
POST http://localhost:8080/api/v1/auth/login
Content-Type: application/json

{
  "email": "atarqiudeen@gmail.com",
  "password": "SecurePassword123"
}
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": { ... },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

---

## Common Errors & Solutions

### Error: "email verification not found"
**Cause:** You skipped Step 1 & 2
**Solution:** Complete email OTP verification first

### Error: "email not verified"
**Cause:** You sent OTP but didn't verify it
**Solution:** Complete Step 2 with the correct OTP

### Error: "phone verification not found"
**Cause:** You skipped Step 3 & 4
**Solution:** Complete phone OTP verification first

### Error: "phone not verified"
**Cause:** You sent OTP but didn't verify it
**Solution:** Complete Step 4 with the correct OTP

### Error: "user already exists"
**Cause:** Email is already registered
**Solution:** Use a different email or login instead

### Error: "invalid or expired OTP"
**Cause:** Wrong OTP or OTP expired (10 minutes)
**Solution:** Request a new OTP and verify within 10 minutes

### Error: "maximum OTP attempts exceeded"
**Cause:** Too many wrong OTP attempts (max 3)
**Solution:** Request a new OTP

---

## Quick Testing Tips

### 1. Use Postman Collection
The collection has all requests pre-configured with variables. Just:
1. Update `test_email` and `test_phone` variables
2. Run requests in order (1-6)
3. Copy OTPs from console/email/SMS
4. Update `email_otp` and `phone_otp` variables

### 2. Development Mode
In development, OTPs are printed to console even if email/SMS is configured:
```
Email OTP for atarqiudeen@gmail.com: 123456
```

### 3. Testing Without Email/SMS
If you haven't configured email or SMS:
- OTPs will print to console
- You can still complete the full flow
- Perfect for testing the API logic

### 4. Multiple User Types
Test different user types by changing `user_type`:
```json
{
  "user_type": "customer"          // Regular user
  "user_type": "restaurant_owner"  // Restaurant owner
  "user_type": "rider"             // Delivery rider
  "user_type": "super_admin"       // Platform admin
}
```

---

## Troubleshooting

### Server Issues
```bash
# Check if server is running
curl http://localhost:8080/health

# Should return:
# {"status":"ok","message":"QuickBite API is running"}
```

### Database Issues
```bash
# Check if database exists
psql -l | grep quickbite_db

# If not, create it:
createdb quickbite_db
```

### Email Not Sending
1. Check `.env` file has email configuration
2. For Gmail: Use app password, not regular password
3. Check console for error messages
4. OTP still prints to console as fallback

### SMS Not Sending
1. Check Arkesel API key in `.env`
2. Verify phone number format (Ghana: 0241234567)
3. Check console for error messages
4. OTP still prints to console as fallback

---

## Next Steps

After successful registration:
- ✅ User account created
- ✅ JWT token generated
- ✅ Ready to use protected endpoints
- 🚀 Start building features!

---

## Need Help?

- Check error messages in server console
- Review [API Endpoints](api-endpoints.md) documentation
- See [Postman Testing Guide](postman-testing-guide.md)
- Check [Email Setup Guide](email-setup-guide.md) for email configuration
