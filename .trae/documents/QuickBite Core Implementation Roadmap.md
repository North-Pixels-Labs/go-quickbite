## Repository Overview
- Language: Go; Web: Gin; ORM: GORM; DB: Postgres
- Entry point: `cmd/main.go` — config, DB, services, middleware, routes, server start
- Config: `internal/config/config.go` — env-driven Server/DB/JWT/SMS/Email
- DB: `internal/database/` — GORM connection and `AutoMigrate`
- Auth: `internal/services/auth/` (JWT, refresh, OTP); middleware in `internal/api/middleware/auth_middleware.go`
- Routes: `internal/api/routes/routes.go` — `/api/v1` with rich auth endpoints (email/phone OTP, register, login, refresh, logout)
- Notifications: `internal/services/notification/` — email and Arkesel SMS
- Utilities: `internal/utils/` — responses, OTP, password, token hashing

## Alignment With Specs
- Implemented: OTP email/phone flows, JWT access/refresh, blacklist, auth routes, email/SMS services
- Partially present: Users, RefreshTokens, TokenBlacklist
- Missing (per core specs): Restaurants, Menu, Orders, Payments, Riders, DeliveryZones, UserLocations, Notifications, Reviews, SuperAdmin actions, SystemSettings, OrderAnalytics, RiderOrderRequests, DeliveryConfirmations

## Conventions To Follow
- Route grouping under `/api/v1`; protected routes use `RequireAuth`
- Standard JSON responses via `internal/utils/response.go`
- UUID primary keys with `BeforeCreate` hooks; token hashing for storage
- Request validation via Gin binding/validator; decimal for money

## Phase 1: Models & Migrations
- Add GORM models: Addresses, UserProfiles (extend as needed), UserLocations, Restaurants, RestaurantStaff, MenuCategories, MenuItems, MenuItemOptions, MenuItemOptionValues, Riders, RiderDocuments, Orders, OrderItems, OrderItemOptions, OrderStatusHistory, PaymentMethods, Payments, Reviews, Notifications, DeliveryZones, RiderOrderRequests, DeliveryConfirmations, SuperAdminActions, SystemSettings, OrderAnalytics
- Update `internal/database/migrate.go` to `AutoMigrate` the above; consider PostGIS fields via `type: geography/geometry` for polygons
- Adopt `shopspring/decimal` for money fields; enums mapped to strings

## Phase 2: Auth & Onboarding Flows
- Extend register flow to create `Users`, `UserProfiles`, `UserLocations` after email/phone verification
- Add endpoints to set dietary preferences and optional password setup
- Ensure login via OTP-only and password-based both supported

## Phase 3: Restaurant Owner Setup
- Protected endpoints: create/update restaurant, upload docs, set operating hours, delivery fees/minimums, define `DeliveryZones`
- Menu management: categories/items/options CRUD; availability toggles
- Staff management: create staff, assign roles/permissions (`RestaurantStaff`)

## Phase 4: Customer Ordering
- Discovery endpoint: restaurants near `UserLocations` filtered by zones, hours, rating
- Menu browsing endpoints per restaurant/category
- Order create endpoint: items/options, totals (subtotal, delivery fee, tax, tip), generate `order_number`, `delivery_code`, `qr_code`
- Payment integration stub: Paystack mobile money/cards; persist `PaymentMethods` and `Payments`

## Phase 5: Order Lifecycle & Notifications
- Staff flow: confirm → preparing → ready; status endpoints and `OrderStatusHistory`
- Notifications: create `OrderNotifications`; deliver via email/SMS and in-app
- Rider assignment: if platform delivery, create `RiderOrderRequests` to nearby available riders; first accept wins

## Phase 6: Rider Operations
- Rider registration/verification; vehicle/doc uploads (`RiderDocuments`)
- Online/availability toggles; location tracking fields
- Pickup and delivery flows; delivery confirmation via code entry or QR (`DeliveryConfirmations`)

## Phase 7: Super Admin
- Verification queues and actions: approve/reject restaurants and riders; audit via `SuperAdminActions`
- System settings CRUD: fees, taxes, promotions via `SystemSettings`

## Phase 8: Real-time & Tracking
- WebSocket endpoints for order status updates to customer/restaurant/rider dashboards
- Redis pub/sub for multi-instance notifications; optional asynq for background jobs

## Phase 9: Analytics & Reports
- Scheduled jobs to aggregate into `OrderAnalytics`
- Dashboards endpoints for restaurant owners and admins

## API Surface Summary
- `/auth/*` — email/phone OTP, register, login, refresh, logout
- `/restaurants/*` — create/update, verification status, zones
- `/menus/*` — categories/items/options CRUD
- `/orders/*` — create, status transitions, history
- `/riders/*` — registration, docs, availability, assignments
- `/admin/*` — verification queues, system settings
- `/notifications/*` — list and mark-read
- `/analytics/*` — summaries and metrics

## Security & Compliance
- Enforce JWT + role checks (`user_type`) per route; staff and admin restrictions
- Token blacklist checks in middleware; rate limiting for OTP endpoints
- PII protection and audit trails; tokenized payment methods

## Dependencies To Add (if missing)
- `shopspring/decimal` (money), `go-redis/redis`, `gorilla/websocket`, Paystack client (SDK or custom), `github.com/google/uuid`

## Testing & Acceptance
- Unit tests for services/handlers using `httptest` + `testify`
- Integration tests for auth, menu, order lifecycle
- Mock providers for email/SMS/Paystack in tests

## Next Action After Approval
- Implement Phase 1 (models/migrations) and Phase 2 (auth onboarding), then expose initial endpoints under `/api/v1` keeping existing patterns.