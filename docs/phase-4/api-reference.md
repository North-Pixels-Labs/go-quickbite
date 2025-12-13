# Phase 4 API Reference

This reference documents the main endpoints implemented for customer ordering, discovery, menu browsing, payments, rider assignment, and delivery confirmation. Each section includes example requests and code references.

## Authentication

- Protected endpoints require an `Authorization: Bearer <access_token>` header.
- Middleware: `internal/api/routes/routes.go:59-64`.

## Discovery

- List by city
  - `GET /api/v1/discovery/restaurants?city=Accra`
  - Handler: `internal/api/handlers/discovery_handler.go:22-28`

- Near me (requires auth)
  - `GET /api/v1/discovery/restaurants/near-me`
  - Handler: `internal/api/handlers/discovery_handler.go:30-36`

- Nearby by coordinates
  - `GET /api/v1/discovery/restaurants/nearby?lat=5.6037&lng=-0.1870&radius_km=5&use_zones=true`
  - Handler: `internal/api/handlers/discovery_handler.go:38-71`
  - Service (fallback): `internal/services/discovery/geospatial.go:16-29`

### Examples

```bash
curl "http://localhost:8080/api/v1/discovery/restaurants?city=Accra"

curl "http://localhost:8080/api/v1/discovery/restaurants/nearby?lat=5.6037&lng=-0.1870&radius_km=5"
```

## Menu (Public)

- Categories
  - `GET /api/v1/restaurants/:id/menu/categories`
  - Handler: `internal/api/handlers/menu_handler.go:34-42`

- Items
  - `GET /api/v1/restaurants/:id/menu/items`
  - Handler: `internal/api/handlers/menu_handler.go:56-64`

### Example

```bash
curl "http://localhost:8080/api/v1/restaurants/<restaurant_id>/menu/items"
```

## Orders

- Create order
  - `POST /api/v1/orders`
  - Handler: `internal/api/handlers/order_handler.go:20-28`
  - Service: `internal/services/order/order_service.go:53-101`

Request body:

```json
{
  "restaurant_id": "<uuid>",
  "delivery_address_id": "<uuid>",
  "tip_amount": 200,
  "items": [
    {
      "menu_item_id": "<uuid>",
      "quantity": 2,
      "option_value_ids": ["<uuid>", "<uuid>"],
      "special_instructions": "Extra spicy"
    }
  ],
  "special_instructions": "Leave at front desk"
}
```

Example:

```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "restaurant_id": "<uuid>",
    "delivery_address_id": "<uuid>",
    "tip_amount": 200,
    "items": [{
      "menu_item_id": "<uuid>",
      "quantity": 2,
      "option_value_ids": [],
      "special_instructions": "Extra spicy"
    }]
  }'
```

- Update status
  - `PUT /api/v1/orders/:id/status`
  - Handler: `internal/api/handlers/order_handler.go:30-40`
  - Service: `internal/services/order/order_service.go:103-169`

```bash
curl -X PUT http://localhost:8080/api/v1/orders/<order_id>/status \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status":"confirmed"}'
```

- Confirm delivery (code)
  - `POST /api/v1/orders/:id/confirm-delivery/code`
  - Handler: `internal/api/handlers/order_handler.go:42-52`
  - Service: `internal/services/order/order_service.go:171-188`

```bash
curl -X POST http://localhost:8080/api/v1/orders/<order_id>/confirm-delivery/code \
  -H "Authorization: Bearer $RIDER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"code":"1234"}'
```

## Payments (Paystack Stub)

- Initiate payment
  - `POST /api/v1/orders/:id/payments`
  - Handler: `internal/api/handlers/payment_handler.go:17-27`
  - Service: `internal/services/payment/payment_service.go:41-71`

Mobile money request:

```json
{
  "type": "mobile_money",
  "provider": "paystack",
  "phone_number": "0200000000",
  "network": "mtn"
}
```

Card request:

```json
{
  "type": "card",
  "provider": "paystack"
}
```

Webhook
  - `POST /api/v1/webhooks/paystack`
  - Handler: `internal/api/handlers/payment_handler.go:29-37`
  - Service: `internal/services/payment/payment_service.go:74-100`

## Rider Assignments (Platform Delivery)

- Create assignment requests
  - `POST /api/v1/orders/:id/assignments`
  - Handler: `internal/api/handlers/order_handler.go:54-61`
  - Service: `internal/services/order/order_service.go:213-257`

- Accept assignment
  - `POST /api/v1/orders/:id/assignments/accept`
  - Handler: `internal/api/handlers/order_handler.go:63-71`
  - Service: `internal/services/order/order_service.go:261-281`

## Status Transitions

- Valid transitions: see `internal/services/order/order_service.go:137-153`
- Role checks: `internal/services/order/order_service.go:109-135`