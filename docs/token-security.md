# Token Security - Hashing Implementation

## Security Issue Fixed

### ❌ Before (Insecure):
Tokens were stored in plain text in the database:

```sql
SELECT * FROM refresh_tokens;
-- token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTNlMDBhYmYtOGI1Ny00ZDdhLWIxMjUtYWRkMjE4MmE5MWY1IiwiZW1haWwiOiJhdGFycWl1ZGVlbkBnbWFpbC5jb20iLCJ1c2VyX3R5cGUiOiJjdXN0b21lciIsInRva2VuX3R5cGUiOiJyZWZyZXNoIiwiZXhwIjoxNzYyODA0MjQ1LCJuYmYiOjE3NjIxOTk0NDUsImlhdCI6MTc2MjE5OTQ0NX0.qG8A6EZFZq7cDNiHZbeguDDO6z9rEBVVlgLmSPBxZXw
```

**Risk:** If database is compromised, attacker can use tokens immediately!

### ✅ After (Secure):
Tokens are hashed before storage using SHA-256:

```sql
SELECT * FROM refresh_tokens;
-- token_hash: 5f3a8c9d2e1b4a7f6c8d9e0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c
```

**Benefit:** Even if database is compromised, tokens cannot be used!

---

## How It Works

### 1. Token Generation
```go
// Generate JWT token (not hashed)
tokenPair, err := jwtService.GenerateTokenPair(user)
// tokenPair.RefreshToken = "eyJhbGc..."
```

### 2. Token Hashing
```go
// Hash token before storing
tokenHash := utils.HashToken(tokenPair.RefreshToken)
// tokenHash = "5f3a8c9d2e1b4a7f..."

// Store only the hash
refreshToken := &models.RefreshToken{
    UserID:    user.ID,
    TokenHash: tokenHash,  // ← Hashed, not plain text
    ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
}
```

### 3. Token Verification
```go
// When client sends token, hash it and compare
clientToken := "eyJhbGc..."
tokenHash := utils.HashToken(clientToken)

// Find by hash in database
storedToken, err := repo.FindByToken(clientToken)
// Internally: WHERE token_hash = SHA256(clientToken)
```

---

## Implementation Details

### Hash Function (SHA-256)
```go
func HashToken(token string) string {
    hash := sha256.Sum256([]byte(token))
    return hex.EncodeToString(hash[:])
}
```

**Properties:**
- One-way function (cannot reverse)
- Deterministic (same input = same output)
- Fast to compute
- 64 character hex string output

### Database Schema

**Before:**
```sql
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    token VARCHAR(500) NOT NULL UNIQUE,  -- ❌ Plain text
    expires_at TIMESTAMP NOT NULL,
    is_revoked BOOLEAN DEFAULT FALSE
);
```

**After:**
```sql
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    token_hash VARCHAR(64) NOT NULL UNIQUE,  -- ✅ Hashed (SHA-256)
    expires_at TIMESTAMP NOT NULL,
    is_revoked BOOLEAN DEFAULT FALSE
);
```

---

## Security Benefits

### 1. Database Breach Protection
**Scenario:** Attacker gains read access to database

**Before (Plain Text):**
- ❌ Attacker copies all tokens
- ❌ Can immediately use them
- ❌ Can impersonate any user
- ❌ Valid until expiry (7 days)

**After (Hashed):**
- ✅ Attacker sees only hashes
- ✅ Cannot reverse hashes to get tokens
- ✅ Cannot use hashes as tokens
- ✅ Users remain protected

### 2. SQL Injection Protection
**Scenario:** SQL injection vulnerability

**Before:**
```sql
-- Attacker could extract tokens
SELECT token FROM refresh_tokens WHERE user_id = '...'
```

**After:**
```sql
-- Attacker only gets useless hashes
SELECT token_hash FROM refresh_tokens WHERE user_id = '...'
```

### 3. Insider Threat Protection
**Scenario:** Malicious database administrator

**Before:**
- ❌ Can see and copy all tokens
- ❌ Can impersonate users

**After:**
- ✅ Can only see hashes
- ✅ Cannot impersonate users

---

## What's Protected

### ✅ Refresh Tokens (Hashed)
```go
type RefreshToken struct {
    TokenHash string `gorm:"type:varchar(64);not null;uniqueIndex"`
}
```

### ✅ Blacklisted Tokens (Hashed)
```go
type TokenBlacklist struct {
    TokenHash string `gorm:"type:varchar(64);not null;uniqueIndex"`
}
```

### ⚠️ Access Tokens (Not Stored)
Access tokens are **never stored** in the database - they're only:
- Generated and sent to client
- Validated on each request
- Blacklisted on logout (hash stored)

---

## Performance Impact

### Hash Computation Time
- SHA-256 is very fast (~1-2 microseconds)
- Negligible impact on API performance
- Worth the security benefit

### Database Queries
- No change in query performance
- Still using indexed unique column
- Hash comparison is exact match (fast)

---

## Comparison with Other Approaches

### 1. Plain Text Storage
```
Security: ❌ Very Low
Performance: ✅ Fast
Recommendation: Never use
```

### 2. SHA-256 Hashing (Current)
```
Security: ✅ High
Performance: ✅ Fast
Recommendation: Good for tokens
```

### 3. Bcrypt Hashing
```
Security: ✅ Very High
Performance: ❌ Slow (intentionally)
Recommendation: Use for passwords, not tokens
```

### 4. Encryption
```
Security: ⚠️ Medium (if key is compromised)
Performance: ⚠️ Medium
Recommendation: Not needed for tokens
```

---

## Why SHA-256 for Tokens?

### ✅ Advantages:
1. **Fast** - No performance impact
2. **One-way** - Cannot reverse
3. **Deterministic** - Same token = same hash
4. **Standard** - Well-tested algorithm
5. **Fixed length** - Always 64 characters

### ❌ Why not Bcrypt?
- Bcrypt is intentionally slow (good for passwords)
- Would slow down every token validation
- Overkill for tokens (they expire anyway)

### ❌ Why not Encryption?
- Encryption is reversible (with key)
- If encryption key is compromised, all tokens exposed
- More complex to implement
- Not necessary for this use case

---

## Migration Guide

If you have existing tokens in plain text:

### Option 1: Force Re-login (Recommended)
```sql
-- Delete all existing tokens
TRUNCATE TABLE refresh_tokens;
TRUNCATE TABLE token_blacklist;

-- Users will need to login again
-- New tokens will be hashed automatically
```

### Option 2: Hash Existing Tokens (Not Possible)
```
❌ Cannot hash existing tokens in database
❌ We don't have the original tokens
❌ Clients have the tokens, not the server
✅ Must force re-login
```

---

## Testing

### Verify Hashing Works

```bash
# 1. Login and get tokens
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password"}'

# 2. Check database
psql quickbite_db -c "SELECT token_hash FROM refresh_tokens LIMIT 1;"

# Should see hash like:
# 5f3a8c9d2e1b4a7f6c8d9e0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c

# 3. Try to use the hash as token (should fail)
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"5f3a8c9d2e1b4a7f6c8d9e0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c"}'

# Should return: "invalid refresh token"
```

---

## Best Practices

### ✅ Do:
1. Always hash tokens before storing
2. Use SHA-256 for token hashing
3. Use Bcrypt for password hashing
4. Never log tokens (even hashed)
5. Use HTTPS in production
6. Rotate tokens regularly
7. Implement token expiry

### ❌ Don't:
1. Store tokens in plain text
2. Log tokens to console/files
3. Send tokens in URLs
4. Store tokens in localStorage (use httpOnly cookies if possible)
5. Use weak hashing (MD5, SHA1)
6. Reuse tokens across sessions

---

## Security Checklist

- [x] Tokens hashed before storage (SHA-256)
- [x] Passwords hashed before storage (Bcrypt)
- [x] Tokens have expiry times
- [x] Token blacklisting implemented
- [x] JWT signature validation
- [x] HTTPS enforced (production)
- [ ] Rate limiting on auth endpoints (TODO)
- [ ] Brute force protection (TODO)
- [ ] Token rotation on refresh (✅ Already implemented)
- [ ] Audit logging (TODO)

---

## Summary

**Security Improvement:**
- ✅ Tokens now hashed with SHA-256
- ✅ Database breach won't expose tokens
- ✅ No performance impact
- ✅ Industry standard approach

**What Changed:**
- `refresh_tokens.token` → `refresh_tokens.token_hash`
- `token_blacklist.token` → `token_blacklist.token_hash`
- All token storage now uses `utils.HashToken()`

**Migration:**
- Existing users must re-login
- New tokens automatically hashed
- No code changes needed for clients

**Result:** 🔒 Significantly improved security with minimal effort!
