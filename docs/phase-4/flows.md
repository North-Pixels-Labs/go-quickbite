# Phase 4 Flows

This guide walks through the core flows: discovery → menu → order → payment → assignment → delivery confirmation. It references the exact code locations for handlers and services.

## 1) Discover and Browse

1. Discover nearby restaurants
   - `GET /api/v1/discovery/restaurants/nearby?lat=...&lng=...&radius_km=...&use_zones=true`
   - Handler: `internal/api/handlers/discovery_handler.go:38-71`
   - Repo geospatial query (zones): `internal/domain/repositories/restaurant_repository.go:66-82`

2. Browse menu for a restaurant
   - Categories: `GET /api/v1/restaurants/:id/menu/categories`
     - Handler: `internal/api/handlers/menu_handler.go:34-42`
   - Items: `GET /api/v1/restaurants/:id/menu/items`
     - Handler: `internal/api/handlers/menu_handler.go:56-64`

## 2) Create Order

1. Build order payload with items and option value IDs
   - Endpoint: `POST /api/v1/orders`
   - Handler: `internal/api/handlers/order_handler.go:20-28`
   - Service: `internal/services/order/order_service.go:53-101`

2. Server computes:
   - Unique `order_number` and `delivery_code` (4-digit)
   - Subtotal from item unit price × quantity + option value modifiers
   - Totals: `subtotal + delivery_fee + tax + tip`
   - Sets `uses_platform_delivery` based on `Restaurant.has_own_delivery`

3. Data models:
   - Order: `internal/domain/models/order.go:11-43`
   - OrderItem: `internal/domain/models/order_item.go:9-21`
   - OrderItemOption: `internal/domain/models/order_item_option.go:9-18`

## 3) Payment Initiation (Customer)

1. Initiate payment for the order
   - Endpoint: `POST /api/v1/orders/:id/payments`
   - Handler: `internal/api/handlers/payment_handler.go:17-27`
   - Service: `internal/services/payment/payment_service.go:41-71`

2. Modes supported:
   - Card: initializes Paystack transaction (`internal/payments/paystack.go:38-50`)
   - Mobile Money: charges via Paystack (`internal/payments/paystack.go:69-81`)

3. Webhook processing
   - `POST /api/v1/webhooks/paystack`
   - Handler: `internal/api/handlers/payment_handler.go:29-37`
   - Service: `internal/services/payment/payment_service.go:74-100`
   - HMAC SHA-512 signature verification with secret key

## 4) Restaurant Processing

1. Status transitions (Owner/Staff)
   - Endpoint: `PUT /api/v1/orders/:id/status`
   - Handler: `internal/api/handlers/order_handler.go:30-40`
   - Service transitions and role checks: `internal/services/order/order_service.go:103-169`
   - Valid transitions: `internal/services/order/order_service.go:137-153`

2. Notifications
   - Customer in-app + SMS/email: `internal/services/order/order_service.go:192-211`
   - Restaurant owner in-app: `internal/services/order/order_service.go:200-202`

## 5) Rider Assignment (Platform Delivery)

1. Create assignment requests
   - Endpoint: `POST /api/v1/orders/:id/assignments`
   - Handler: `internal/api/handlers/order_handler.go:54-61`
   - Service: `internal/services/order/order_service.go:213-257`
   - Select riders within zones or online within ~8 km and notify via SMS/in-app

2. Rider accepts assignment
   - Endpoint: `POST /api/v1/orders/:id/assignments/accept`
   - Handler: `internal/api/handlers/order_handler.go:63-71`
   - Service: `internal/services/order/order_service.go:261-281`
   - Order updated to `picked_up` and rider set

## 6) Delivery Confirmation (Rider)

1. Rider confirms delivery with code
   - Endpoint: `POST /api/v1/orders/:id/confirm-delivery/code`
   - Handler: `internal/api/handlers/order_handler.go:42-52`
   - Service: `internal/services/order/order_service.go:171-188`

2. Order set to `delivered` and status history recorded

## End-to-End Example (Curl)

```bash
# 1) Discover nearby restaurants
curl "http://localhost:8080/api/v1/discovery/restaurants/nearby?lat=5.6037&lng=-0.1870&radius_km=5"

# 2) Browse menu items for a restaurant
curl "http://localhost:8080/api/v1/restaurants/<restaurant_id>/menu/items"

# 3) Create an order (requires auth)
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "<uuid>",
    "delivery_address_id": "<uuid>",
    "tip_amount": 200,
    "items": [{"menu_item_id": "<uuid>", "quantity": 2, "option_value_ids": []}]
  }'

# 4) Restaurant confirms and prepares
curl -X PUT http://localhost:8080/api/v1/orders/<order_id>/status \
  -H "Authorization: Bearer $OWNER_OR_STAFF_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status":"confirmed"}'

# 5) Initiate payment (customer)
curl -X POST http://localhost:8080/api/v1/orders/<order_id>/payments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"mobile_money","provider":"paystack","phone_number":"0200000000","network":"mtn"}'

# 6) Create rider assignment requests (owner/staff)
curl -X POST http://localhost:8080/api/v1/orders/<order_id>/assignments \
  -H "Authorization: Bearer $OWNER_OR_STAFF_TOKEN"

# 7) Rider accepts assignment
curl -X POST http://localhost:8080/api/v1/orders/<order_id>/assignments/accept \
  -H "Authorization: Bearer $RIDER_TOKEN"

# 8) Rider confirms delivery with code
curl -X POST http://localhost:8080/api/v1/orders/<order_id>/confirm-delivery/code \
  -H "Authorization: Bearer $RIDER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"code":"1234"}'
```