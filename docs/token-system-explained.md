# Token System Explained - Access & Refresh Tokens

## Why Two Tokens?

QuickBite uses a **dual-token system** for better security and user experience:

### Access Token (Short-lived: 15 minutes)
- Used for API requests
- Contains user info (ID, email, type)
- Expires quickly for security
- Sent in Authorization header

### Refresh Token (Long-lived: 168 hours / 7 days)
- Used to get new access tokens
- Stored in database
- Can be revoked anytime
- Enables "remember me" functionality

---

## How It Works

### 1. Login/Registration Flow

```
User logs in
    ↓
Server generates:
  - Access Token (15min)
  - Refresh Token (168h / 7 days)
    ↓
Both tokens sent to client
    ↓
Refresh token stored in database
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

### 2. Making API Requests

```
Client → API Request
Header: Authorization: Bearer <access_token>
    ↓
Server validates access token
    ↓
If valid → Process request
If expired → Return 401 Unauthorized
```

### 3. Token Refresh Flow

```
Access token expires (15min)
    ↓
Client sends refresh token
POST /api/v1/auth/refresh
    ↓
Server validates refresh token:
  - Check JWT signature
  - Check database (not revoked)
  - Check expiry
    ↓
Generate new token pair
    ↓
Revoke old refresh token
Store new refresh token
    ↓
Return new tokens to client
```

### 4. Logout Flow

```
User clicks logout
    ↓
POST /api/v1/auth/logout
Header: Authorization: Bearer <access_token>
    ↓
Server revokes ALL refresh tokens for user
    ↓
Client deletes stored tokens
    ↓
User logged out
```

---

## Security Benefits

### 1. Short Access Token Lifetime
**Problem Solved:** If access token is stolen, attacker only has 15 minutes of access

**Before (24h token):**
- Token stolen → 24 hours of unauthorized access
- Can't revoke until expiry
- High security risk

**After (15min access + 7d refresh):**
- Access token stolen → Only 15 minutes of access
- Refresh token can be revoked immediately
- Much lower security risk

### 2. Refresh Token Revocation
**Problem Solved:** Can invalidate sessions immediately

**Use Cases:**
- User logs out → Revoke refresh tokens
- Suspicious activity → Revoke all sessions
- Password change → Revoke all sessions
- Device lost → Revoke specific session

### 3. Database Tracking
**Problem Solved:** Know who's logged in and from where

**Benefits:**
- Track active sessions
- See login history
- Detect suspicious logins
- Force logout from all devices

---

## Token Comparison

| Feature | Access Token | Refresh Token |
|---------|--------------|---------------|
| **Lifetime** | 15 minutes | 168h (7 days) |
| **Purpose** | API requests | Get new access token |
| **Storage** | Memory/localStorage | Database + client |
| **Revocable** | No (expires naturally) | Yes (database) |
| **Contains** | User info | User ID only |
| **Sent With** | Every API request | Only refresh endpoint |
| **Security** | High (short-lived) | Very High (revocable) |

---

## Client Implementation

### Storing Tokens

```javascript
// After login/registration
const response = await fetch('/api/v1/auth/login', {
  method: 'POST',
  body: JSON.stringify({ email, password })
});

const data = await response.json();

// Store tokens
localStorage.setItem('access_token', data.data.access_token);
localStorage.setItem('refresh_token', data.data.refresh_token);
```

### Making Authenticated Requests

```javascript
async function apiRequest(url, options = {}) {
  const accessToken = localStorage.getItem('access_token');
  
  const response = await fetch(url, {
    ...options,
    headers: {
      ...options.headers,
      'Authorization': `Bearer ${accessToken}`
    }
  });
  
  // If 401, try to refresh
  if (response.status === 401) {
    const refreshed = await refreshAccessToken();
    if (refreshed) {
      // Retry request with new token
      return apiRequest(url, options);
    } else {
      // Refresh failed, redirect to login
      window.location.href = '/login';
    }
  }
  
  return response;
}
```

### Refreshing Tokens

```javascript
async function refreshAccessToken() {
  const refreshToken = localStorage.getItem('refresh_token');
  
  try {
    const response = await fetch('/api/v1/auth/refresh', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken })
    });
    
    if (response.ok) {
      const data = await response.json();
      
      // Update stored tokens
      localStorage.setItem('access_token', data.data.access_token);
      localStorage.setItem('refresh_token', data.data.refresh_token);
      
      return true;
    }
    
    return false;
  } catch (error) {
    return false;
  }
}
```

### Logout

```javascript
async function logout() {
  const accessToken = localStorage.getItem('access_token');
  
  await fetch('/api/v1/auth/logout', {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${accessToken}`
    }
  });
  
  // Clear stored tokens
  localStorage.removeItem('access_token');
  localStorage.removeItem('refresh_token');
  
  // Redirect to login
  window.location.href = '/login';
}
```

---

## API Endpoints

### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user": { ... },
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "expires_in": 900,
    "token_type": "Bearer"
  }
}
```

### Refresh Token
```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJhbGc..."
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "expires_in": 900,
    "token_type": "Bearer"
  }
}
```

### Logout
```http
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
```

**Response:**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

---

## Configuration

### Environment Variables

```env
# Access token expires in 15 minutes
JWT_ACCESS_EXPIRY=15m

# Refresh token expires in 7 days (168 hours)
JWT_REFRESH_EXPIRY=168h

# Secret key for signing tokens
JWT_SECRET=your-secret-key
```

**Note:** Go's time.Duration doesn't support "d" for days. Use hours instead:
- 1 day = 24h
- 7 days = 168h
- 30 days = 720h

### Customizing Expiry Times

**Development:**
```env
JWT_ACCESS_EXPIRY=1h     # Longer for easier testing
JWT_REFRESH_EXPIRY=720h  # 30 days - Longer for convenience
```

**Production:**
```env
JWT_ACCESS_EXPIRY=15m    # Short for security
JWT_REFRESH_EXPIRY=168h  # 7 days - Balance security & UX
```

**High Security:**
```env
JWT_ACCESS_EXPIRY=5m     # Very short
JWT_REFRESH_EXPIRY=24h   # 1 day - Require frequent re-login
```

---

## Database Schema

### refresh_tokens Table

```sql
CREATE TABLE refresh_tokens (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id),
  token VARCHAR(500) NOT NULL UNIQUE,
  expires_at TIMESTAMP NOT NULL,
  is_revoked BOOLEAN DEFAULT FALSE,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token ON refresh_tokens(token);
```

---

## Best Practices

### 1. Token Storage
- ✅ **Access Token**: Memory or localStorage
- ✅ **Refresh Token**: httpOnly cookie (most secure) or localStorage
- ❌ **Never**: Store in URL or query params

### 2. Token Rotation
- ✅ Generate new refresh token on each refresh
- ✅ Revoke old refresh token immediately
- ✅ Prevents token reuse attacks

### 3. Cleanup
- ✅ Delete expired tokens regularly (cron job)
- ✅ Delete revoked tokens after 30 days
- ✅ Keeps database clean

### 4. Security
- ✅ Use HTTPS in production
- ✅ Validate tokens on every request
- ✅ Check token type (access vs refresh)
- ✅ Revoke tokens on password change

---

## Troubleshooting

### "Invalid or expired token"
- Access token expired → Use refresh token
- Refresh token expired → User must login again
- Token revoked → User must login again

### "Token is not a refresh token"
- Trying to refresh with access token
- Use the refresh_token, not access_token

### "Refresh token not found"
- Token was revoked (logout)
- Token expired and was cleaned up
- User must login again

---

## Migration from Single Token

If you had the old system with only access tokens:

1. **Update client code** to handle both tokens
2. **Implement refresh logic** before access token expires
3. **Add logout functionality** to revoke tokens
4. **Test token refresh flow** thoroughly
5. **Deploy** and monitor

---

## Summary

**Access Token (15min):**
- Short-lived for security
- Used for API requests
- Can't be revoked

**Refresh Token (168h / 7 days):**
- Long-lived for UX
- Used to get new access tokens
- Can be revoked anytime

**Benefits:**
- ✅ Better security (short access token)
- ✅ Better UX (long refresh token)
- ✅ Session management (revocable)
- ✅ Track active sessions
- ✅ Force logout capability

This is the industry standard for modern authentication!
