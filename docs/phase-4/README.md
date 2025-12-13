# QuickBite Phase 4: Customer Ordering

This document provides an overview of the Phase 4 implementation: customer ordering, discovery, menu browsing, payments, order status lifecycle, rider assignment, and delivery confirmation. It also includes direct code references to relevant handlers, services, and routes in the repository for quick navigation.

## Features

- Discovery: Nearby restaurants by coordinates or city, with optional delivery zone filtering
- Menu browsing: Public endpoints to list categories and items per restaurant
- Order creation: Build cart with items and option values, compute totals and codes
- Status lifecycle: Pending → Confirmed → Preparing → Ready → Picked Up → Out For Delivery → Delivered; cancellations
- Payments: Paystack stub for card and mobile money; signed webhook handler
- Rider assignment: Zone-aware request fan-out and first-accept wins
- Delivery confirmation: 4-digit code entry by rider

## Architecture Overview

- Routes grouped under `/api/v1` (protected routes require JWT)
- Handlers expose HTTP endpoints and delegate logic to services
- Services encapsulate business rules and persistence via repositories
- GORM models and repositories cover orders, items, options, payments, notifications, riders

## Code References

- Routes
  - Orders routes: `internal/api/routes/routes.go:134-141`
  - Discovery routes: `internal/api/routes/routes.go:143-149`
  - Public menu routes: `internal/api/routes/routes.go:152-155`

- Handlers
  - Order: `internal/api/handlers/order_handler.go:20-71`
  - Payment: `internal/api/handlers/payment_handler.go:17-37`
  - Discovery: `internal/api/handlers/discovery_handler.go:22-71`
  - Menu: `internal/api/handlers/menu_handler.go:34-64`

- Services
  - Create order: `internal/services/order/order_service.go:53-101`
  - Update status: `internal/services/order/order_service.go:103-169`
  - Confirm delivery (code): `internal/services/order/order_service.go:171-188`
  - Create assignments: `internal/services/order/order_service.go:213-257`
  - Accept assignment: `internal/services/order/order_service.go:261-281`
  - Payment initiate + webhook: `internal/services/payment/payment_service.go:41-100`
  - Discovery (nearby): `internal/services/discovery/geospatial.go:16-29`

- Paystack Client
  - Initialize transaction: `internal/payments/paystack.go:38-50`
  - Charge mobile money: `internal/payments/paystack.go:69-81`

- Config
  - Paystack keys: `internal/config/config.go:63-66`

- Database
  - AutoMigrate models: `internal/database/migrate.go:18-50`

## Data Model Notes

- `Order` totals are computed from `OrderItem.total_price` plus delivery fee, tax, and tip
- `MenuItemOptionValue.price_modifier` contributes per quantity
- `PaymentMethod.provider_payment_method_id` is optional to support mobile money creation-on-charge

## Security

- JWT required on protected routes; role checks enforced in order status transitions
- Paystack webhook signature verified using HMAC SHA-512

## Quickstart

1. Configure environment variables: see `internal/config/config.go:63-66`
2. Start the server: `go run ./cmd/main.go`
3. Use the API reference in `docs/phase-4/api-reference.md` and flows in `docs/phase-4/flows.md`