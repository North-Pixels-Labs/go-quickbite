# QuickBite API Endpoints

Base URL: `http://localhost:8080/api/v1`

## Authentication Endpoints

### 1. Send Email OTP
**POST** `/auth/email/send-otp`

Send OTP code to email for verification.

**Request Body:**
```json
{
  "email": "user@example.com"
}
```

**Response:**
```json
{
  "success": true,
  "message": "OTP sent to email successfully"
}
```

---

### 2. Verify Email OTP
**POST** `/auth/email/verify-otp`

Verify OTP code sent to email.

**Request Body:**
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
  "message": "Email verified successfully"
}
```

---

### 3. Send Phone OTP
**POST** `/auth/phone/send-otp`

Send OTP code to phone via SMS (Arkesel).

**Request Body:**
```json
{
  "phone": "0241234567"
}
```

**Response:**
```json
{
  "success": true,
  "message": "OTP sent to phone successfully"
}
```

---

### 4. Verify Phone OTP
**POST** `/auth/phone/verify-otp`

Verify OTP code sent to phone.

**Request Body:**
```json
{
  "phone": "0241234567",
  "otp": "123456"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Phone verified successfully"
}
```

---

### 5. Register
**POST** `/auth/register`

Register a new user account. Email and phone must be verified first.

**Request Body:**
```json
{
  "email": "user@example.com",
  "phone": "0241234567",
  "password": "SecurePassword123",
  "user_type": "customer"
}
```

**User Types:**
- `customer`
- `restaurant_owner`
- `restaurant_staff`
- `rider`
- `super_admin`

**Response:**
```json
{
  "success": true,
  "message": "Registration successful",
  "data": {
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "phone": "0241234567",
      "user_type": "customer",
      "is_active": true,
      "is_verified": true,
      "created_at": "2024-01-01T00:00:00Z"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

---

### 6. Login
**POST** `/auth/login`

Authenticate user and return JWT token.

**Request Body:**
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
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "phone": "0241234567",
      "user_type": "customer",
      "is_active": true,
      "last_login": "2024-01-01T00:00:00Z"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

---

## Protected Endpoints

All protected endpoints require the `Authorization` header:

```
Authorization: Bearer <token>
```

### Example Protected Request
```bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## Registration Flow

1. **Send Email OTP** → User receives OTP via email
2. **Verify Email OTP** → Email is verified
3. **Send Phone OTP** → User receives OTP via SMS
4. **Verify Phone OTP** → Phone is verified
5. **Register** → User account is created with JWT token

---

## Error Responses

All errors follow this format:

```json
{
  "success": false,
  "error": "Error message here"
}
```

**Common Error Codes:**
- `400` - Bad Request (validation errors)
- `401` - Unauthorized (invalid credentials or token)
- `403` - Forbidden (insufficient permissions)
- `404` - Not Found
- `500` - Internal Server Error

---

## Testing with cURL

### Complete Registration Flow

```bash
# 1. Send email OTP
curl -X POST http://localhost:8080/api/v1/auth/email/send-otp \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com"}'

# 2. Verify email OTP (check console for OTP)
curl -X POST http://localhost:8080/api/v1/auth/email/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","otp":"123456"}'

# 3. Send phone OTP
curl -X POST http://localhost:8080/api/v1/auth/phone/send-otp \
  -H "Content-Type: application/json" \
  -d '{"phone":"0241234567"}'

# 4. Verify phone OTP (check SMS)
curl -X POST http://localhost:8080/api/v1/auth/phone/verify-otp \
  -H "Content-Type: application/json" \
  -d '{"phone":"0241234567","otp":"654321"}'

# 5. Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email":"test@example.com",
    "phone":"0241234567",
    "password":"SecurePass123",
    "user_type":"customer"
  }'

# 6. Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email":"test@example.com",
    "password":"SecurePass123"
  }'
```

---

## Next Steps

Coming soon:
- User profile management
- Restaurant management
- Menu management
- Order placement
- Payment integration
- Real-time tracking
