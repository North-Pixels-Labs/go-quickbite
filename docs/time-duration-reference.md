# Go Time Duration Reference

## Valid Duration Units

Go's `time.ParseDuration` supports these units:
- `ns` - nanoseconds
- `us` or `µs` - microseconds
- `ms` - milliseconds
- `s` - seconds
- `m` - minutes
- `h` - hours

**Note:** Days, weeks, months, and years are NOT supported!

---

## Common Conversions

### Minutes
```
1 minute  = 1m
5 minutes = 5m
15 minutes = 15m
30 minutes = 30m
```

### Hours
```
1 hour  = 1h
2 hours = 2h
12 hours = 12h
24 hours = 24h
```

### Days (use hours)
```
1 day   = 24h
2 days  = 48h
3 days  = 72h
7 days  = 168h
14 days = 336h
30 days = 720h
```

### Weeks (use hours)
```
1 week  = 168h
2 weeks = 336h
4 weeks = 672h
```

### Combined
```
1 hour 30 minutes = 1h30m
2 hours 15 minutes = 2h15m
1 day 12 hours = 36h
```

---

## QuickBite JWT Configuration

### Recommended Settings

**Development:**
```env
JWT_ACCESS_EXPIRY=1h      # 1 hour - easier testing
JWT_REFRESH_EXPIRY=720h   # 30 days - convenience
```

**Production:**
```env
JWT_ACCESS_EXPIRY=15m     # 15 minutes - security
JWT_REFRESH_EXPIRY=168h   # 7 days - balance
```

**High Security:**
```env
JWT_ACCESS_EXPIRY=5m      # 5 minutes - very secure
JWT_REFRESH_EXPIRY=24h    # 1 day - frequent re-auth
```

**Mobile App:**
```env
JWT_ACCESS_EXPIRY=30m     # 30 minutes - better UX
JWT_REFRESH_EXPIRY=720h   # 30 days - stay logged in
```

---

## Quick Reference Table

| Duration | Hours | Days | Use Case |
|----------|-------|------|----------|
| `5m` | 0.08h | - | Very short access token |
| `15m` | 0.25h | - | Standard access token |
| `30m` | 0.5h | - | Mobile access token |
| `1h` | 1h | - | Dev access token |
| `24h` | 24h | 1 day | Short refresh token |
| `72h` | 72h | 3 days | Medium refresh token |
| `168h` | 168h | 7 days | Standard refresh token |
| `336h` | 336h | 14 days | Long refresh token |
| `720h` | 720h | 30 days | Very long refresh token |

---

## Examples

### OTP Expiry
```env
# 5 minutes
OTP_EXPIRY=5m

# 10 minutes
OTP_EXPIRY=10m

# 15 minutes
OTP_EXPIRY=15m
```

### Session Timeout
```env
# 30 minutes of inactivity
SESSION_TIMEOUT=30m

# 1 hour of inactivity
SESSION_TIMEOUT=1h

# 2 hours of inactivity
SESSION_TIMEOUT=2h
```

### Cache TTL
```env
# 5 minutes cache
CACHE_TTL=5m

# 1 hour cache
CACHE_TTL=1h

# 24 hours cache
CACHE_TTL=24h
```

---

## Common Mistakes

### ❌ Wrong
```env
JWT_REFRESH_EXPIRY=7d      # Error: unknown unit "d"
JWT_REFRESH_EXPIRY=1w      # Error: unknown unit "w"
JWT_REFRESH_EXPIRY=30days  # Error: unknown unit "days"
```

### ✅ Correct
```env
JWT_REFRESH_EXPIRY=168h    # 7 days in hours
JWT_REFRESH_EXPIRY=168h    # 1 week in hours
JWT_REFRESH_EXPIRY=720h    # 30 days in hours
```

---

## Calculator

Need to convert days to hours?

```
Days × 24 = Hours

Examples:
1 day   = 1 × 24  = 24h
7 days  = 7 × 24  = 168h
14 days = 14 × 24 = 336h
30 days = 30 × 24 = 720h
60 days = 60 × 24 = 1440h
90 days = 90 × 24 = 2160h
```

---

## Testing Different Durations

### Quick Testing (Development)
```env
JWT_ACCESS_EXPIRY=5m      # Expires quickly for testing refresh
JWT_REFRESH_EXPIRY=24h    # Short enough to test expiry
```

### Normal Development
```env
JWT_ACCESS_EXPIRY=1h      # Don't expire during development
JWT_REFRESH_EXPIRY=720h   # Stay logged in for a month
```

### Production-like Testing
```env
JWT_ACCESS_EXPIRY=15m     # Same as production
JWT_REFRESH_EXPIRY=168h   # Same as production
```

---

## Summary

- ✅ Use `m` for minutes
- ✅ Use `h` for hours
- ✅ Convert days to hours (days × 24)
- ❌ Don't use `d`, `w`, `days`, `weeks`
- ✅ Combine units: `1h30m` is valid
- ✅ QuickBite default: `15m` access, `168h` refresh
