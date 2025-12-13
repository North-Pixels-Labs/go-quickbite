# QuickBite Phase 3: Restaurant Owner Setup

This document provides an overview of Phase 3: restaurant creation and management, delivery zones, menu management (categories, items, options, option values), image uploads, availability and price updates, and staff management. It includes direct code references for quick navigation.

## Features

- Restaurant management: create, update, get, list owner restaurants
- Operating parameters: delivery fee, minimum order, estimated delivery time, operating hours, own-delivery toggle
- Delivery zones: polygon-based coverage areas with fee/time overrides
- Menu management: categories, items, options, option values; image upload; availability and price updates
- Staff management: create, update, list staff with roles and optional permissions

## Architecture Overview

- Protected routes under `/api/v1/restaurants/*` using JWT auth
- Handlers expose HTTP endpoints; services enforce owner checks and call repositories
- Models capture restaurant, menu, options, zones, and staff state

## Code References

- Routes
  - Restaurant routes: `internal/api/routes/routes.go:101-132`

- Handlers
  - Restaurant: `internal/api/handlers/restaurant_handler.go:20-58`
  - Delivery Zones: `internal/api/handlers/delivery_zone_handler.go:20-52`
  - Menu: `internal/api/handlers/menu_handler.go:22-120`
  - Menu Options: `internal/api/handlers/menu_option_handler.go:20-62`
  - Staff: `internal/api/handlers/staff_handler.go:20-52`

- Services (owner checks and business rules)
  - Create/Update Restaurant: `internal/services/restaurant/restaurant_service.go:172-225`
  - Zones CRUD: `internal/services/restaurant/restaurant_service.go:42-69`
  - Staff CRUD: `internal/services/restaurant/restaurant_service.go:83-108`
  - Categories & Items: `internal/services/restaurant/restaurant_service.go:233-275`
  - Item availability & price: `internal/services/restaurant/restaurant_service.go:277-307`
  - Item image upload/delete: `internal/services/restaurant/restaurant_service.go:317-350`
  - Options & values: `internal/services/restaurant/restaurant_service.go:110-148`

- Models
  - Restaurant: `internal/domain/models/restaurant.go:9-36`
  - MenuCategory: `internal/domain/models/menu_category.go:9-27`
  - MenuItem: `internal/domain/models/menu_item.go:9-31`
  - MenuItemOption: `internal/domain/models/menu_option.go:8-19`
  - MenuItemOptionValue: `internal/domain/models/menu_option_value.go:9-20`
  - DeliveryZone: `internal/domain/models/delivery_zone.go` (referenced by service and routes)
  - RestaurantStaff: `internal/domain/models/restaurant_staff.go:7-28`

## Security

- All Phase 3 endpoints require JWT; owner checks enforced in service methods
- Staff updates require restaurant owner privileges

## Quickstart

1. Authenticate as a restaurant owner to get an access token
2. Use the API reference in `docs/phase-3/api-reference.md`
3. Follow setup flows in `docs/phase-3/flows.md`