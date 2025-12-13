# Phase 3 Flows: Restaurant Owner Setup

This guide covers end-to-end flows for restaurant owners: create and configure a restaurant, define delivery zones, set up menu categories and items with options/values, manage images, toggle availability, update prices, and manage staff.

## 1) Create and Configure Restaurant

1. Create restaurant (auth: owner)
   - `POST /api/v1/restaurants`
   - Handler: `internal/api/handlers/restaurant_handler.go:20-28`
   - Service owner check and create: `internal/services/restaurant/restaurant_service.go:172-198`

   Example:
   ```bash
   curl -X POST http://localhost:8080/api/v1/restaurants \
     -H "Authorization: Bearer $OWNER_TOKEN" \
     -H "Content-Type: application/json" \
     -d '{
       "name":"Pizza Palace",
       "cuisine_type":"Italian",
       "phone":"+233200000000",
       "email":"owner@pizzapalace.com",
       "address_id":"<uuid>",
       "delivery_fee":1000,
       "minimum_order":2000,
       "estimated_delivery_time":45,
       "has_own_delivery":false
     }'
   ```

2. Update operating parameters
   - `PUT /api/v1/restaurants/:id`
   - Handler: `internal/api/handlers/restaurant_handler.go:30-41`
   - Service update: `internal/services/restaurant/restaurant_service.go:200-225`

   Example:
   ```bash
   curl -X PUT http://localhost:8080/api/v1/restaurants/<rest_id> \
     -H "Authorization: Bearer $OWNER_TOKEN" \
     -H "Content-Type: application/json" \
     -d '{"delivery_fee":1200,"minimum_order":2500,"operating_hours":"{\"mon\":\"08:00-22:00\"}","is_active":true}'
   ```

## 2) Define Delivery Zones

1. Create zone
   - `POST /api/v1/restaurants/:id/zones`
   - Handler: `internal/api/handlers/delivery_zone_handler.go:20-30`
   - Service: `internal/services/restaurant/restaurant_service.go:42-49`

   Example:
   ```bash
   curl -X POST http://localhost:8080/api/v1/restaurants/<rest_id>/zones \
     -H "Authorization: Bearer $OWNER_TOKEN" \
     -H "Content-Type: application/json" \
     -d '{"zone_name":"East Legon","polygon_coordinates":"{\"type\":\"Polygon\",\"coordinates\":[...]}","delivery_fee_override":1500,"estimated_delivery_time":50}'
   ```

2. Update zone
   - `PUT /api/v1/restaurants/:id/zones/:zoneId`
   - Handler: `internal/api/handlers/delivery_zone_handler.go:32-44`
   - Service: `internal/services/restaurant/restaurant_service.go:51-65`

3. List zones
   - `GET /api/v1/restaurants/:id/zones`
   - Handler: `internal/api/handlers/delivery_zone_handler.go:46-52`

## 3) Menu Setup

1. Create category
   - `POST /api/v1/restaurants/:id/menu/categories`
   - Handler: `internal/api/handlers/menu_handler.go:22-33`
   - Service: `internal/services/restaurant/restaurant_service.go:233-246`

2. Create item
   - `POST /api/v1/restaurants/:id/menu/items`
   - Handler: `internal/api/handlers/menu_handler.go:44-55`
   - Service: `internal/services/restaurant/restaurant_service.go:262-275`

3. Upload item image
   - `POST /api/v1/restaurants/:id/menu/items/:itemId/image`
   - Handler: `internal/api/handlers/menu_handler.go:66-80`
   - Service: `internal/services/restaurant/restaurant_service.go:317-327`

4. Delete item image
   - `DELETE /api/v1/restaurants/:id/menu/items/:itemId/image`
   - Handler: `internal/api/handlers/menu_handler.go:82-92`
   - Service: `internal/services/restaurant/restaurant_service.go:329-350`

5. Toggle item availability
   - `PUT /api/v1/restaurants/:id/menu/items/:itemId/availability`
   - Handler: `internal/api/handlers/menu_handler.go:94-106`
   - Service: `internal/services/restaurant/restaurant_service.go:281-291`

6. Update item price
   - `PUT /api/v1/restaurants/:id/menu/items/:itemId/price`
   - Handler: `internal/api/handlers/menu_handler.go:108-120`
   - Service: `internal/services/restaurant/restaurant_service.go:297-307`

## 4) Options & Option Values

1. Create option
   - `POST /api/v1/restaurants/:id/menu/items/:itemId/options`
   - Handler: `internal/api/handlers/menu_option_handler.go:20-32`
   - Service: `internal/services/restaurant/restaurant_service.go:117-124`

2. Create option value
   - `POST /api/v1/restaurants/:id/menu/items/:itemId/options/:optionId/values`
   - Handler: `internal/api/handlers/menu_option_handler.go:42-54`
   - Service: `internal/services/restaurant/restaurant_service.go:137-144`

3. List options and values
   - Options: `GET /api/v1/restaurants/:id/menu/items/:itemId/options` (`internal/api/handlers/menu_option_handler.go:33-40`)
   - Values:  `GET /api/v1/restaurants/:id/menu/items/:itemId/options/:optionId/values` (`internal/api/handlers/menu_option_handler.go:56-62`)

## 5) Staff Management

1. Create staff
   - `POST /api/v1/restaurants/:id/staff`
   - Handler: `internal/api/handlers/staff_handler.go:20-30`
   - Service: `internal/services/restaurant/restaurant_service.go:83-90`

2. Update staff
   - `PUT /api/v1/restaurants/:id/staff/:staffId`
   - Handler: `internal/api/handlers/staff_handler.go:32-44`
   - Service: `internal/services/restaurant/restaurant_service.go:92-104`

3. List staff
   - `GET /api/v1/restaurants/:id/staff`
   - Handler: `internal/api/handlers/staff_handler.go:46-52`

## End-to-End Example (Curl)

```bash
# Create a restaurant
curl -X POST http://localhost:8080/api/v1/restaurants -H "Authorization: Bearer $OWNER_TOKEN" -H "Content-Type: application/json" -d '{"name":"Pizza Palace","cuisine_type":"Italian","phone":"+233200000000","email":"owner@pizzapalace.com","address_id":"<uuid>","delivery_fee":1000,"minimum_order":2000,"estimated_delivery_time":45,"has_own_delivery":false}'

# Create a category
curl -X POST http://localhost:8080/api/v1/restaurants/<rest_id>/menu/categories -H "Authorization: Bearer $OWNER_TOKEN" -H "Content-Type: application/json" -d '{"name":"Pizzas","sort_order":10}'

# Create an item
curl -X POST http://localhost:8080/api/v1/restaurants/<rest_id>/menu/items -H "Authorization: Bearer $OWNER_TOKEN" -H "Content-Type: application/json" -d '{"category_id":"<cat_id>","name":"Margherita","price":3500}'

# Upload an item image
curl -X POST http://localhost:8080/api/v1/restaurants/<rest_id>/menu/items/<item_id>/image -H "Authorization: Bearer $OWNER_TOKEN" -F image=@/path/to/image.jpg

# Create an option and value
curl -X POST http://localhost:8080/api/v1/restaurants/<rest_id>/menu/items/<item_id>/options -H "Authorization: Bearer $OWNER_TOKEN" -H "Content-Type: application/json" -d '{"name":"Size","type":"single","is_required":true}'
curl -X POST http://localhost:8080/api/v1/restaurants/<rest_id>/menu/items/<item_id>/options/<option_id>/values -H "Authorization: Bearer $OWNER_TOKEN" -H "Content-Type: application/json" -d '{"name":"Large","price_modifier":500}'

# Create a delivery zone
curl -X POST http://localhost:8080/api/v1/restaurants/<rest_id>/zones -H "Authorization: Bearer $OWNER_TOKEN" -H "Content-Type: application/json" -d '{"zone_name":"East Legon","polygon_coordinates":"{\"type\":\"Polygon\",\"coordinates\":[...]}","delivery_fee_override":1500}'

# Create staff
curl -X POST http://localhost:8080/api/v1/restaurants/<rest_id>/staff -H "Authorization: Bearer $OWNER_TOKEN" -H "Content-Type: application/json" -d '{"user_id":"<uuid>","role":"Staff"}'
```