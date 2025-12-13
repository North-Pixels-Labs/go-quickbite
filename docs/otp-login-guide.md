# OTP Login Guide - Passwordless Authentication

QuickBite now supports **passwordless login** using OTP (One-Time Password) via email or SMS!

## Why OTP Login?

### Benefits:

- ✅ **No password to remember** - Users don't need to create/remember passwords
- ✅ **More secure** - No password to be stolen or leaked
- ✅ **Faster login** - Just enter email/phone and OTP
- ✅ **Better UX** - Especially for mobile users
- ✅ **Reduces support** - No "forgot password" requests

### Use Cases:

- Quick checkout for customers
- Mobile app login
- Temporary access
- High-security operations
- Users who prefer passwordless

---

## Login Methods Available

QuickBite supports **3 login methods**:

| Method        | Endpoint              | Use Case               |
| ------------- | --------------------- | ---------------------- |
| **Password**  | `/auth/login`         | Traditional login      |
| **Email OTP** | `/auth/login/email/*` | Passwordless via email |
| **Phone OTP** | `/auth/login/phone/*` | Passwordless via SMS   |

---

## 1. Email OTP Login

### Step 1: Request OTP

**Endpoint:** `POST /api/v1/auth/login/email/send-otp`

**Request:**

```json
{
  "email": "user@example.com"
}
```

**Response:**

```json
{
  "success": true,
  "message": "Login OTP sent to email successfully"
}
```

**What happens:**

- System checks if user exists
- Generates 6-digit OTP
- Sends email with OTP
- OTP valid for 10 minutes
- Max 3 attempts

### Step 2: Verify OTP & Login

**Endpoint:** `POST /api/v1/auth/login/email/verify-otp`

**Request:**

```json
{
  "email": "user@example.com",
  "otp": "123456"
}
```

**Response:**

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": { ... },
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "expires_in": 900,
    "token_type": "Bearer"
  }
}
```

---

## 2. Phone OTP Login

### Step 1: Request OTP

**Endpoint:** `POST /api/v1/auth/login/phone/send-otp`

**Request:**

```json
{
  "phone": "0241234567"
}
```

**Response:**

```json
{
  "success": true,
  "message": "Login OTP sent to phone successfully"
}
```

**What happens:**

- System checks if user exists
- Generates 6-digit OTP
- Sends SMS via Arkesel
- OTP valid for 10 minutes
- Max 3 attempts

### Step 2: Verify OTP & Login

**Endpoint:** `POST /api/v1/auth/login/phone/verify-otp`

**Request:**

```json
{
  "phone": "0241234567",
  "otp": "654321"
}
```

**Response:**

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": { ... },
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "expires_in": 900,
    "token_type": "Bearer"
  }
}
```

---

## 3. Password Login (Traditional)

**Endpoint:** `POST /api/v1/auth/login`

**Request:**

```json
{
  "email": "user@example.com",
  "password": "SecurePassword123"
}
```

**Response:**

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": { ... },
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "expires_in": 900,
    "token_type": "Bearer"
  }
}
```

---

## Token Blacklisting

### Enhanced Logout

QuickBite now supports **token blacklisting** for immediate logout!

**Endpoint:** `POST /api/v1/auth/logout/blacklist`

**Headers:**

```
Authorization: Bearer <access_token>
```

**Response:**

```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

**What happens:**

1. Revokes all refresh tokens
2. Blacklists current access token
3. Token immediately invalid
4. User must login again

### Regular Logout

**Endpoint:** `POST /api/v1/auth/logout`

**Headers:**

```
Authorization: Bearer <access_token>
```

**Response:**

```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

**What happens:**

1. Revokes all refresh tokens
2. Access token still valid until expiry (15 min)
3. Use blacklist logout for immediate effect

---

## Client Implementation

### Email OTP Login Flow

```javascript
// Step 1: Request OTP
async function requestEmailOTP(email) {
  const response = await fetch("/api/v1/auth/login/email/send-otp", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email }),
  });

  const data = await response.json();
  if (data.success) {
    // Show OTP input form
    showOTPInput();
  }
}

// Step 2: Verify OTP and login
async function verifyEmailOTP(email, otp) {
  const response = await fetch("/api/v1/auth/login/email/verify-otp", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email, otp }),
  });

  const data = await response.json();
  if (data.success) {
    // Store tokens
    localStorage.setItem("access_token", data.data.access_token);
    localStorage.setItem("refresh_token", data.data.refresh_token);

    // Redirect to dashboard
    window.location.href = "/dashboard";
  }
}
```

### Phone OTP Login Flow

```javascript
// Step 1: Request OTP
async function requestPhoneOTP(phone) {
  const response = await fetch("/api/v1/auth/login/phone/send-otp", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ phone }),
  });

  const data = await response.json();
  if (data.success) {
    // Show OTP input form
    showOTPInput();
  }
}

// Step 2: Verify OTP and login
async function verifyPhoneOTP(phone, otp) {
  const response = await fetch("/api/v1/auth/login/phone/verify-otp", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ phone, otp }),
  });

  const data = await response.json();
  if (data.success) {
    // Store tokens
    localStorage.setItem("access_token", data.data.access_token);
    localStorage.setItem("refresh_token", data.data.refresh_token);

    // Redirect to dashboard
    window.location.href = "/dashboard";
  }
}
```

### Logout with Blacklist

```javascript
async function logoutWithBlacklist() {
  const accessToken = localStorage.getItem("access_token");

  await fetch("/api/v1/auth/logout/blacklist", {
    method: "POST",
    headers: {
      Authorization: `Bearer ${accessToken}`,
    },
  });

  // Clear tokens
  localStorage.removeItem("access_token");
  localStorage.removeItem("refresh_token");

  // Redirect to login
  window.location.href = "/login";
}
```

---

## Security Features

### OTP Security

- ✅ 6-digit random code
- ✅ 10-minute expiry
- ✅ Maximum 3 attempts
- ✅ One-time use only
- ✅ Secure generation (crypto/rand)

### Token Blacklisting

- ✅ Immediate token revocation
- ✅ Database-backed blacklist
- ✅ Checked on every request
- ✅ Auto-cleanup of expired tokens
- ✅ Prevents token reuse

### Rate Limiting (Recommended)

```go
// TODO: Add rate limiting
// - Max 3 OTP requests per email/phone per hour
// - Max 5 login attempts per IP per hour
// - Exponential backoff on failures
```

---

## Error Handling

### Common Errors

**User not found:**

```json
{
  "success": false,
  "error": "user not found"
}
```

**Invalid OTP:**

```json
{
  "success": false,
  "error": "invalid or expired OTP"
}
```

**Max attempts exceeded:**

```json
{
  "success": false,
  "error": "maximum OTP attempts exceeded"
}
```

**OTP expired:**

```json
{
  "success": false,
  "error": "OTP has expired"
}
```

**Account deactivated:**

```json
{
  "success": false,
  "error": "account is deactivated"
}
```

**Token blacklisted:**

```json
{
  "success": false,
  "error": "Token has been revoked"
}
```

---

## Testing

### Test Email OTP Login

```bash
# 1. Request OTP
curl -X POST http://localhost:8080/api/v1/auth/login/email/send-otp \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com"}'

# 2. Check console for OTP, then verify
curl -X POST http://localhost:8080/api/v1/auth/login/email/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","otp":"123456"}'
```

### Test Phone OTP Login

```bash
# 1. Request OTP
curl -X POST http://localhost:8080/api/v1/auth/login/phone/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone":"0241234567"}'

# 2. Check SMS for OTP, then verify
curl -X POST http://localhost:8080/api/v1/auth/login/phone/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone":"0241234567","otp":"654321"}'
```

### Test Logout with Blacklist

```bash
curl -X POST http://localhost:8080/api/v1/auth/logout/blacklist \
  -H "Authorization: Bearer <your_access_token>"
```

---

## Database Schema

### token_blacklist Table

```sql
CREATE TABLE token_blacklist (
  id UUID PRIMARY KEY,
  token VARCHAR(500) NOT NULL UNIQUE,
  user_id UUID NOT NULL REFERENCES users(id),
  expires_at TIMESTAMP NOT NULL,
  reason VARCHAR(100),
  created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_token_blacklist_token ON token_blacklist(token);
CREATE INDEX idx_token_blacklist_user_id ON token_blacklist(user_id);
CREATE INDEX idx_token_blacklist_expires_at ON token_blacklist(expires_at);
```

---

## Best Practices

### For Email OTP:

- ✅ Use professional email templates
- ✅ Include company branding
- ✅ Clear expiry time
- ✅ Security warnings
- ✅ Support contact info

### For Phone OTP:

- ✅ Keep SMS short and clear
- ✅ Include app name
- ✅ Mention expiry time
- ✅ Use reliable SMS provider (Arkesel)

### For Token Blacklisting:

- ✅ Use blacklist logout for security-critical operations
- ✅ Regular logout for normal logouts
- ✅ Clean up expired tokens daily
- ✅ Monitor blacklist size

---

## Comparison

| Feature         | Password Login | Email OTP   | Phone OTP    |
| --------------- | -------------- | ----------- | ------------ |
| **Speed**       | Fast           | Medium      | Medium       |
| **Security**    | Medium         | High        | High         |
| **UX**          | Traditional    | Modern      | Modern       |
| **Cost**        | Free           | Email cost  | SMS cost     |
| **Offline**     | ✅ Yes         | ❌ No       | ❌ No        |
| **Remember Me** | ✅ Yes         | Via tokens  | Via tokens   |
| **Best For**    | Desktop        | Email users | Mobile users |

---

## Summary

QuickBite now supports **3 login methods**:

1. **Password Login** - Traditional, fast, works offline
2. **Email OTP Login** - Passwordless, secure, modern
3. **Phone OTP Login** - Passwordless, mobile-friendly, secure

Plus **token blacklisting** for immediate logout!

Choose the method that best fits your users' needs. Most modern apps offer all three options.
