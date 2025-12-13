# QuickBite Phase 2: Auth & Onboarding

This document covers email/phone OTP verification, registration, password and passwordless login, refresh/logout, and initial profile/location onboarding. It includes direct code references for handlers, services, middleware, and routes.

## Features

- Email OTP: send and verify
- Phone OTP: send and verify
- Registration: creates `User`, `UserProfile`, optional `UserLocation`
- Login: password-based and OTP (email or phone)
- Token lifecycle: access + refresh, refresh, logout, blacklist
- Middleware: JWT validation and role gating

## Architecture Overview

- Auth routes under `/api/v1/auth/*` (public for OTP, register, login; protected for logout)
- Handlers perform validation and call `AuthService`
- `AuthService` manages OTP, user creation, token generation, and revocation
- JWT service issues and validates access/refresh tokens; blacklist checked in middleware

## Code References

- Routes
  - Setup: `internal/api/routes/routes.go:67-99`

- Handlers
  - Email OTP send/verify: `internal/api/handlers/auth_handler.go:23-76`
  - Phone OTP send/verify: `internal/api/handlers/auth_handler.go:78-131`
  - Register: `internal/api/handlers/auth_handler.go:133-163`
  - Password login: `internal/api/handlers/auth_handler.go:165-198`
  - Refresh: `internal/api/handlers/auth_handler.go:200-231`
  - Logout: `internal/api/handlers/auth_handler.go:233-254`
  - Email OTP login: `internal/api/handlers/auth_handler.go:256-316`
  - Phone OTP login: `internal/api/handlers/auth_handler.go:318-378`
  - Logout + blacklist: `internal/api/handlers/auth_handler.go:380-416`

- Services
  - Send/Verify Email OTP: `internal/services/auth/auth_service.go:84-162`
  - Send/Verify Phone OTP: `internal/services/auth/auth_service.go:164-234`
  - Register + profile/location + tokens: `internal/services/auth/auth_service.go:236-348`
  - Password login + tokens: `internal/services/auth/auth_service.go:350-395`
  - Refresh flow: `internal/services/auth/auth_service.go:397-456`
  - Logout: `internal/services/auth/auth_service.go:458-461`
  - Send login email OTP: `internal/services/auth/auth_service.go:463-512`
  - Login with email OTP: `internal/services/auth/auth_service.go:514-559`

- Middleware
  - RequireAuth and role gating: `internal/api/middleware/auth_middleware.go:33-103`
  - Get user fields for handlers: `internal/api/middleware/auth_middleware.go:105-130`

- JWT
  - Generate and validate: `internal/services/auth/jwt.go:33-46,68-85`

- Config
  - JWT expiries and secrets: `internal/config/config.go:92-111`
  - OTP settings and providers: `internal/config/config.go:112-129,120-124`

## Security

- OTP attempts limited via `OTP.MaxAttempts`; expiry enforced
- Access tokens checked against blacklist; refresh tokens revoked on refresh
- Passwords hashed using `internal/utils/password.go` (referenced by auth service)

## Quickstart

1. Request and verify email and phone OTP
2. Register user with optional password and location
3. Login via password or OTP
4. Use refresh when access expires; logout to revoke
5. See `docs/phase-2/api-reference.md` and `docs/phase-2/flows.md`