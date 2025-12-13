# Phase 2 Flows: Auth & Onboarding

Guided flows for OTP verification, registration, password/OTP login, refresh and logout. Includes curl examples and direct code references.

## 1) Verify Email & Phone

1. Send email OTP
   - `POST /api/v1/auth/email/send-otp`
   - Handler: `internal/api/handlers/auth_handler.go:23-48`
   - Service: `internal/services/auth/auth_service.go:84-120`
   - Example:
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/email/send-otp \
     -H "Content-Type: application/json" \
     -d '{"email":"user@example.com"}'
   ```

2. Verify email OTP
   - `POST /api/v1/auth/email/verify-otp`
   - Handler: `internal/api/handlers/auth_handler.go:50-76`
   - Service: `internal/services/auth/auth_service.go:122-162`
   - Example:
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/email/verify-otp \
     -H "Content-Type: application/json" \
     -d '{"email":"user@example.com","otp":"123456"}'
   ```

3. Send phone OTP
   - `POST /api/v1/auth/phone/send-otp`
   - Handler: `internal/api/handlers/auth_handler.go:78-103`
   - Service: `internal/services/auth/auth_service.go:164-192`
   - Example:
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/phone/send-otp \
     -H "Content-Type: application/json" \
     -d '{"phone":"+233200000000"}'
   ```

4. Verify phone OTP
   - `POST /api/v1/auth/phone/verify-otp`
   - Handler: `internal/api/handlers/auth_handler.go:105-131`
   - Service: `internal/services/auth/auth_service.go:194-234`
   - Example:
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/phone/verify-otp \
     -H "Content-Type: application/json" \
     -d '{"phone":"+233200000000","otp":"123456"}'
   ```

## 2) Register User

1. Register after OTPs are verified
   - `POST /api/v1/auth/register`
   - Handler: `internal/api/handlers/auth_handler.go:133-163`
   - Service: `internal/services/auth/auth_service.go:236-348`
   - Creates `User`, `UserProfile`, optionally `UserLocation`, and returns token pair
   - Example:
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/register \
     -H "Content-Type: application/json" \
     -d '{
       "email":"user@example.com",
       "phone":"+233200000000",
       "password":"StrongPassword!",
       "user_type":"customer",
       "first_name":"Ama",
       "last_name":"Mensah",
       "location":{
         "address_line_1":"14 High Street",
         "city":"Accra",
         "region":"Greater Accra",
         "latitude":5.6037,
         "longitude":-0.1870,
         "is_default":true
       }
     }'
   ```

## 3) Login

1. Password login
   - `POST /api/v1/auth/login`
   - Handler: `internal/api/handlers/auth_handler.go:165-198`
   - Service: `internal/services/auth/auth_service.go:350-395`
   - Example:
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/login \
     -H "Content-Type: application/json" \
     -d '{"email":"user@example.com","password":"StrongPassword!"}'
   ```

2. Passwordless login via email OTP
   - Send OTP: `POST /api/v1/auth/login/email/send-otp`
     - Handler: `internal/api/handlers/auth_handler.go:256-281`
     - Service: `internal/services/auth/auth_service.go:463-512`
   - Verify OTP: `POST /api/v1/auth/login/email/verify-otp`
     - Handler: `internal/api/handlers/auth_handler.go:283-316`
     - Service: `internal/services/auth/auth_service.go:514-559`

3. Passwordless login via phone OTP
   - Send OTP: `POST /api/v1/auth/login/phone/send-otp`
     - Handler: `internal/api/handlers/auth_handler.go:318-343`
   - Verify OTP: `POST /api/v1/auth/login/phone/verify-otp`
     - Handler: `internal/api/handlers/auth_handler.go:345-378`

## 4) Refresh & Logout

1. Refresh token
   - `POST /api/v1/auth/refresh`
   - Handler: `internal/api/handlers/auth_handler.go:200-231`
   - Service: `internal/services/auth/auth_service.go:397-456`
   - Example:
   ```bash
   curl -X POST http://localhost:8080/api/v1/auth/refresh \
     -H "Content-Type: application/json" \
     -d '{"refresh_token":"<refresh_jwt>"}'
   ```

2. Logout (revoke all refresh tokens; protected)
   - `POST /api/v1/auth/logout`
   - Handler: `internal/api/handlers/auth_handler.go:233-254`

3. Logout with blacklist (also blacklist current access token; protected)
   - `POST /api/v1/auth/logout/blacklist`
   - Handler: `internal/api/handlers/auth_handler.go:380-416`

## Notes & Security

- OTP expiry and attempts enforced: `internal/config/config.go:112-129`
- Blacklist check in middleware: `internal/api/middleware/auth_middleware.go:53-64`
- JWT token types and expiry: `internal/services/auth/jwt.go:33-46,68-85`