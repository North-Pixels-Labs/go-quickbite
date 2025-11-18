# Phase 6 — Rider Operations

## Overview

Implements full rider lifecycle: registration artifacts, online/availability toggles, live location updates, assignment request handling, pickup and delivery status transitions, and delivery confirmation via code or QR. Real-time status updates are exposed via Server-Sent Events (SSE) streams. This phase is secured with `rider` role checks.

## Key Models

- Rider: online/availability, live coordinates, verification status, rating
- RiderDocuments: uploaded verification artifacts
- RiderOrderRequests: notifications of available deliveries; statuses: `sent`, `viewed`, `accepted`, `declined`, `expired`
- Orders: rider assignment, status transitions: `picked_up`, `out_for_delivery`, `delivered`
- DeliveryConfirmations: logs of successful code/QR confirmations

## Endpoints

### Rider Profile & State

- `GET /api/v1/riders/me` — returns rider profile
- `PUT /api/v1/riders/me/online` — body `{ "online": true|false }`
- `PUT /api/v1/riders/me/availability` — body `{ "available": true|false }`
- `PUT /api/v1/riders/me/location` — body `{ "latitude": number, "longitude": number }`

### Rider Documents

- `POST /api/v1/riders/me/documents` — body matches RiderDocument schema
- `GET /api/v1/riders/me/documents` — lists rider documents

### Assignment Requests

- `GET /api/v1/riders/me/requests` — lists recent requests
- `PUT /api/v1/riders/me/requests/:id/viewed` — marks viewed
- `PUT /api/v1/riders/me/requests/:id/decline` — declines
- Accepting is done via `POST /api/v1/orders/:id/assignments/accept`

### Delivery Confirmation

- `POST /api/v1/orders/:id/confirm-delivery/code` — body `{ "code": "1234" }`
- `POST /api/v1/orders/:id/confirm-delivery/qr` — body `{ "qr": "<string>" }`

## Request/Response Examples

### Set Online

Request:

```
PUT /api/v1/riders/me/online
Authorization: Bearer <token>
Content-Type: application/json

{ "online": true }
```

Response:

```
200 OK
{ "success": true, "message": "Updated", "data": { "id": "...", "is_online": true, "is_available": false } }
```

### Update Location

Request:

```
PUT /api/v1/riders/me/location
Authorization: Bearer <token>
Content-Type: application/json

{ "latitude": 5.6037, "longitude": -0.1870 }
```

Response:

```
200 OK
{ "success": true, "message": "Updated", "data": { "current_latitude": 5.6037, "current_longitude": -0.1870 } }
```

### List Assignment Requests

Request:

```
GET /api/v1/riders/me/requests
Authorization: Bearer <token>
```

Response:

```
200 OK
{ "success": true, "message": "Requests", "data": [ { "order_id": "...", "status": "sent", "sent_at": "..." } ] }
```

### Confirm Delivery by Code

Request:

```
POST /api/v1/orders/{orderId}/confirm-delivery/code
Authorization: Bearer <token>
Content-Type: application/json

{ "code": "1234" }
```

Response:

```
200 OK
{ "success": true, "message": "Delivery confirmed", "data": { "status": "delivered" } }
```

## Status Transitions

- Rider-initiated transitions: `picked_up` → `out_for_delivery` → `delivered`
- Restaurant/staff transitions: `confirmed` → `preparing` → `ready`
- Customer can cancel before pickup
- Valid transitions are enforced in `UpdateStatus`; invalid sequences return errors

## Real-time Streams

- SSE endpoint: `GET /api/v1/realtime/orders/{id}/stream`
- Topic naming: `order:{orderID}`
- Emits messages on status changes (e.g., `confirmed`, `picked_up`, `out_for_delivery`, `delivered`)

## Security

- All rider endpoints require JWT and `user_type = rider`
- Delivery confirmation validates that the requesting rider is assigned to the order

## Error Handling

- `401 Unauthorized` when JWT missing/invalid
- `403 Forbidden` when user role or assignment does not permit action
- `400 Bad Request` for invalid payloads or confirmation values

## Operational Notes

- Setting `online = false` automatically clears `is_available`
- Location updates enable zone-based and radius-based assignment targeting
- Viewed/declined requests help reduce notification noise and assignment contention

## Acceptance Criteria

- Rider can toggle online/availability and update location
- Rider can upload/list documents
- Rider can view and act on assignment requests
- Rider can confirm delivery via 4-digit code or QR
- Customers, restaurants, and riders receive order status updates in real-time via SSE