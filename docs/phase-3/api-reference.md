# Phase 3 API Reference

This reference documents restaurant owner setup endpoints: restaurants, delivery zones, menu categories/items/options/values, item image uploads, availability/price updates, and staff management.

## Authentication

- Protected endpoints require `Authorization: Bearer <access_token>`.
- JWT middleware applied to the `/api/v1` protected group: `internal/api/routes/routes.go:59-64`.

## Restaurants

- Create restaurant
  - `POST /api/v1/restaurants`
  - Handler: `internal/api/handlers/restaurant_handler.go:20-28`
  - Service: `internal/services/restaurant/restaurant_service.go:172-198`
  - Body:
    ```json
    {
      "name": "Pizza Palace",
      "description": "Gourmet pizzas",
      "cuisine_type": "Italian",
      "phone": "+233200000000",
      "email": "owner@pizzapalace.com",
      "address_id": "<uuid>",
      "delivery_fee": 1000,
      "minimum_order": 2000,
      "estimated_delivery_time": 45,
      "has_own_delivery": false
    }
    ```

- Update restaurant
  - `PUT /api/v1/restaurants/:id`
  - Handler: `internal/api/handlers/restaurant_handler.go:30-41`
  - Service: `internal/services/restaurant/restaurant_service.go:200-225`
  - Body (any subset):
    ```json
    {
      "description": "Updated description",
      "delivery_fee": 1200,
      "minimum_order": 2500,
      "estimated_delivery_time": 40,
      "operating_hours": "{\"mon\":\"08:00-22:00\"}",
      "is_active": true
    }
    ```

- Get restaurant
  - `GET /api/v1/restaurants/:id`
  - Handler: `internal/api/handlers/restaurant_handler.go:43-50`

- List owner restaurants
  - `GET /api/v1/restaurants`
  - Handler: `internal/api/handlers/restaurant_handler.go:52-58`

## Delivery Zones

- List zones
  - `GET /api/v1/restaurants/:id/zones`
  - Handler: `internal/api/handlers/delivery_zone_handler.go:46-52`

- Create zone
  - `POST /api/v1/restaurants/:id/zones`
  - Handler: `internal/api/handlers/delivery_zone_handler.go:20-30`
  - Service: `internal/services/restaurant/restaurant_service.go:42-49`
  - Body:
    ```json
    {
      "zone_name": "East Legon",
      "polygon_coordinates": "{\"type\":\"Polygon\",\"coordinates\":[...]}",
      "delivery_fee_override": 1500,
      "estimated_delivery_time": 50
    }
    ```

- Update zone
  - `PUT /api/v1/restaurants/:id/zones/:zoneId`
  - Handler: `internal/api/handlers/delivery_zone_handler.go:32-44`
  - Service: `internal/services/restaurant/restaurant_service.go:51-65`

## Menu Categories & Items

- List categories
  - `GET /api/v1/restaurants/:id/menu/categories`
  - Handler: `internal/api/handlers/menu_handler.go:35-42`

- Create category
  - `POST /api/v1/restaurants/:id/menu/categories`
  - Handler: `internal/api/handlers/menu_handler.go:22-33`
  - Service: `internal/services/restaurant/restaurant_service.go:233-246`
  - Body:
    ```json
    {
      "name": "Pizzas",
      "description": "All pizza varieties",
      "sort_order": 10
    }
    ```

- List items
  - `GET /api/v1/restaurants/:id/menu/items`
  - Handler: `internal/api/handlers/menu_handler.go:57-64`

- Create item
  - `POST /api/v1/restaurants/:id/menu/items`
  - Handler: `internal/api/handlers/menu_handler.go:44-55`
  - Service: `internal/services/restaurant/restaurant_service.go:262-275`
  - Body:
    ```json
    {
      "category_id": "<uuid>",
      "name": "Margherita",
      "description": "Classic",
      "price": 3500,
      "image_url": null,
      "is_vegetarian": true,
      "is_vegan": false,
      "is_gluten_free": false,
      "calories": 800,
      "preparation_time": 20,
      "sort_order": 0
    }
    ```

- Upload item image
  - `POST /api/v1/restaurants/:id/menu/items/:itemId/image` (multipart form; field `image`)
  - Handler: `internal/api/handlers/menu_handler.go:66-80`
  - Service: `internal/services/restaurant/restaurant_service.go:317-327`

- Delete item image
  - `DELETE /api/v1/restaurants/:id/menu/items/:itemId/image`
  - Handler: `internal/api/handlers/menu_handler.go:82-92`
  - Service: `internal/services/restaurant/restaurant_service.go:329-350`

- Update item availability
  - `PUT /api/v1/restaurants/:id/menu/items/:itemId/availability`
  - Handler: `internal/api/handlers/menu_handler.go:94-106`
  - Service: `internal/services/restaurant/restaurant_service.go:281-291`
  - Body:
    ```json
    { "is_available": false }
    ```

- Update item price
  - `PUT /api/v1/restaurants/:id/menu/items/:itemId/price`
  - Handler: `internal/api/handlers/menu_handler.go:108-120`
  - Service: `internal/services/restaurant/restaurant_service.go:297-307`
  - Body:
    ```json
    { "price": 3800 }
    ```

## Menu Options & Values

- List options
  - `GET /api/v1/restaurants/:id/menu/items/:itemId/options`
  - Handler: `internal/api/handlers/menu_option_handler.go:33-40`

- Create option
  - `POST /api/v1/restaurants/:id/menu/items/:itemId/options`
  - Handler: `internal/api/handlers/menu_option_handler.go:20-32`
  - Service: `internal/services/restaurant/restaurant_service.go:117-124`
  - Body:
    ```json
    { "name": "Size", "type": "single", "is_required": true, "sort_order": 0 }
    ```

- List option values
  - `GET /api/v1/restaurants/:id/menu/items/:itemId/options/:optionId/values`
  - Handler: `internal/api/handlers/menu_option_handler.go:56-62`

- Create option value
  - `POST /api/v1/restaurants/:id/menu/items/:itemId/options/:optionId/values`
  - Handler: `internal/api/handlers/menu_option_handler.go:42-54`
  - Service: `internal/services/restaurant/restaurant_service.go:137-144`
  - Body:
    ```json
    { "name": "Large", "price_modifier": 500, "is_default": false, "sort_order": 10 }
    ```

## Staff Management

- List staff
  - `GET /api/v1/restaurants/:id/staff`
  - Handler: `internal/api/handlers/staff_handler.go:46-52`

- Create staff
  - `POST /api/v1/restaurants/:id/staff`
  - Handler: `internal/api/handlers/staff_handler.go:20-30`
  - Service: `internal/services/restaurant/restaurant_service.go:83-90`
  - Body:
    ```json
    { "user_id": "<uuid>", "role": "Staff", "permissions": "{\"order\":true}" }
    ```

- Update staff
  - `PUT /api/v1/restaurants/:id/staff/:staffId`
  - Handler: `internal/api/handlers/staff_handler.go:32-44`
  - Service: `internal/services/restaurant/restaurant_service.go:92-104`
  - Body (any subset):
    ```json
    { "role": "Manager", "permissions": "{\"kitchen\":true}", "is_active": true }
    ```