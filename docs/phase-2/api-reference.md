# Phase 2 API Reference

Endpoints for email/phone OTP verification, registration, password and OTP login, refresh, logout, and blacklist.

## Authentication

- Protected endpoints require `Authorization: Bearer <access_token>`.
- Routes setup: `internal/api/routes/routes.go:67-99`.

## Email OTP

- Send email OTP
  - `POST /api/v1/auth/email/send-otp`
  - Handler: `internal/api/handlers/auth_handler.go:23-48`
  - Service: `internal/services/auth/auth_service.go:84-120`
  - Body:
    ```json
    { "email": "user@example.com" }
    ```

- Verify email OTP
  - `POST /api/v1/auth/email/verify-otp`
  - Handler: `internal/api/handlers/auth_handler.go:50-76`
  - Service: `internal/services/auth/auth_service.go:122-162`
  - Body:
    ```json
    { "email": "user@example.com", "otp": "123456" }
    ```

## Phone OTP

- Send phone OTP
  - `POST /api/v1/auth/phone/send-otp`
  - Handler: `internal/api/handlers/auth_handler.go:78-103`
  - Service: `internal/services/auth/auth_service.go:164-192`
  - Body:
    ```json
    { "phone": "+233200000000" }
    ```

- Verify phone OTP
  - `POST /api/v1/auth/phone/verify-otp`
  - Handler: `internal/api/handlers/auth_handler.go:105-131`
  - Service: `internal/services/auth/auth_service.go:194-234`
  - Body:
    ```json
    { "phone": "+233200000000", "otp": "123456" }
    ```

## Registration

- Register
  - `POST /api/v1/auth/register`
  - Handler: `internal/api/handlers/auth_handler.go:133-163`
  - Service: `internal/services/auth/auth_service.go:236-348`
  - Body (email+phone must be verified first):
    ```json
    {
      "email": "user@example.com",
      "phone": "+233200000000",
      "password": "optional-strong-password",
      "user_type": "customer",
      "first_name": "Ama",
      "last_name": "Mensah",
      "preferences": "{\"diet\":\"vegetarian\"}",
      "location": {
        "address_line_1": "14 High Street",
        "city": "Accra",
        "region": "Greater Accra",
        "latitude": 5.6037,
        "longitude": -0.1870,
        "is_default": true
      }
    }
    ```

Response includes `user` and token pair.

## Login

- Password login
  - `POST /api/v1/auth/login`
  - Handler: `internal/api/handlers/auth_handler.go:165-198`
  - Service: `internal/services/auth/auth_service.go:350-395`
  - Body:
    ```json
    { "email": "user@example.com", "password": "your-password" }
    ```

- Send email OTP (login)
  - `POST /api/v1/auth/login/email/send-otp`
  - Handler: `internal/api/handlers/auth_handler.go:256-281`
  - Service: `internal/services/auth/auth_service.go:463-512`
  - Body:
    ```json
    { "email": "user@example.com" }
    ```

- Login with email OTP
  - `POST /api/v1/auth/login/email/verify-otp`
  - Handler: `internal/api/handlers/auth_handler.go:283-316`
  - Service: `internal/services/auth/auth_service.go:514-559`
  - Body:
    ```json
    { "email": "user@example.com", "otp": "123456" }
    ```

- Send phone OTP (login)
  - `POST /api/v1/auth/login/phone/send-otp`
  - Handler: `internal/api/handlers/auth_handler.go:318-343`

- Login with phone OTP
  - `POST /api/v1/auth/login/phone/verify-otp`
  - Handler: `internal/api/handlers/auth_handler.go:345-378`

## Token Refresh & Logout

- Refresh token
  - `POST /api/v1/auth/refresh`
  - Handler: `internal/api/handlers/auth_handler.go:200-231`
  - Service: `internal/services/auth/auth_service.go:397-456`
  - Body:
    ```json
    { "refresh_token": "<refresh_jwt>" }
    ```

- Logout (protected)
  - `POST /api/v1/auth/logout`
  - Handler: `internal/api/handlers/auth_handler.go:233-254`
  - Revokes user refresh tokens.

- Logout with blacklist (protected)
  - `POST /api/v1/auth/logout/blacklist`
  - Handler: `internal/api/handlers/auth_handler.go:380-416`
  - Blacklists current access token as well.

## Notes

- OTP expiry and max attempts configured in `internal/config/config.go:112-129`.
- JWT expiries configured in `internal/config/config.go:92-111`.
- Middleware enforces blacklist and extracts user claims: `internal/api/middleware/auth_middleware.go:33-80`.