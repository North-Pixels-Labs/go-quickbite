# QuickBite - Go Tools & Packages

This document outlines the tools and packages that will be used for building the QuickBite food delivery platform.

## Core Framework & Web

- **Gin** (already installed) - Fast HTTP web framework for REST APIs
- **gin-contrib/cors** - CORS middleware for frontend integration

## Database & ORM

- **GORM** - Go ORM for database operations with PostgreSQL
- **PostgreSQL driver** (github.com/lib/pq or pgx)
- **golang-migrate** - Database migrations management

## Authentication & Security

- **golang-jwt/jwt** - JWT token generation and validation
- **bcrypt** (golang.org/x/crypto/bcrypt) - Password hashing
- **validator** (already via Gin) - Request validation
- **uuid** (github.com/google/uuid) - UUID generation for primary keys

## Payment Integration

- **Paystack Go SDK** - For Ghana mobile money and card payments (MTN, Vodafone, Airtel)
- Custom HTTP client for Paystack API if no official SDK

## SMS & Email

- **Arkesel**  - SMS OTP for Ghana phone numbers
- **gomail** - Email service for OTP and notifications
- **gomail** - Email sending library

## Real-time & WebSockets

- **gorilla/websocket** - WebSocket support for real-time order tracking
- **Redis** - Pub/sub for real-time notifications and caching

## Location & Mapping

- **go-geom** - Geospatial operations for delivery zones (polygon calculations)
- **Google Maps API** or **Mapbox** - Geocoding, distance calculations, routing

## File Upload & Storage

- **local storage** or **Cloudinary** - Image storage for restaurant logos, menu items, documents
- **multipart** (built-in) - File upload handling

## Background Jobs & Queuing

- **asynq** - Redis-based task queue for async operations (notifications, analytics)
- **cron** (github.com/robfig/cron) - Scheduled tasks (payment processing, analytics aggregation)

## Caching & Performance

- **Redis** (go-redis/redis) - Caching restaurant data, menu items, user sessions
- **groupcache** - In-memory caching layer

## Logging & Monitoring

- **zap** or **logrus** - Structured logging
- **prometheus** - Metrics collection
- **sentry** - Error tracking and monitoring

## Testing

- **testify** - Testing assertions and mocks
- **gomock** - Mock generation
- **httptest** (built-in) - HTTP testing

## Configuration

- **viper** - Configuration management (env files, JSON, YAML)
- **godotenv** - .env file loading

## Utilities

- **go-playground/validator** (already via Gin) - Struct validation
- **decimal** (shopspring/decimal) - Precise decimal calculations for money
- **carbon** - Date/time manipulation

## Project Structure

```
cmd/
  main.go                    # Application entry point
internal/
  api/
    handlers/                # HTTP handlers
    middleware/              # Auth, CORS, logging
    routes/                  # Route definitions
  domain/
    models/                  # Database models (GORM)
    repositories/            # Data access layer
  services/
    auth/                    # Authentication service
    payment/                 # Paystack integration
    notification/            # SMS, email, push
    location/                # Geospatial operations
    order/                   # Order processing
  config/                    # Configuration
  utils/                     # Helper functions
pkg/                         # Reusable packages
migrations/                  # Database migrations
```

## Why These Tools?

### Ghana-Specific Features
- **Paystack** - Leading payment gateway in Ghana supporting MTN Mobile Money, Vodafone Cash, and AirtelTigo Money
- **Arkesel** - Reliable SMS delivery for Ghana phone numbers with OTP support
- **Local phone number validation** - Support for Ghana phone formats

### Real-time Capabilities
- **WebSockets** - Live order tracking for customers, restaurants, and riders
- **Redis Pub/Sub** - Real-time notifications across multiple server instances
- **Background jobs** - Async processing for notifications and analytics

### Geospatial Operations
- **go-geom** - Efficient polygon calculations for delivery zones
- **PostGIS** (PostgreSQL extension) - Database-level geospatial queries
- **Maps API** - Distance calculations and routing for riders

### Scalability
- **Redis caching** - Reduce database load for frequently accessed data (menus, restaurants)
- **Background jobs** - Offload heavy operations (email, SMS, analytics)
- **Database indexing** - Optimized queries for location-based searches

### Multi-tenant Support
- **Row-level security** - Isolate restaurant data
- **Role-based permissions** - Different access levels for owners, staff, riders
- **Audit trails** - Track all super admin actions

### Money Handling
- **shopspring/decimal** - Precise decimal arithmetic to avoid floating-point errors
- **Currency support** - Handle GHS (Ghana Cedis) and USD
- **Transaction logging** - Complete audit trail for all payments

## Development Workflow

1. **Database migrations** - Version-controlled schema changes
2. **Environment configuration** - Separate configs for dev, staging, production
3. **API documentation** - Auto-generated from code comments
4. **Testing** - Unit tests, integration tests, E2E tests
5. **CI/CD** - Automated testing and deployment
6. **Monitoring** - Real-time error tracking and performance metrics

This stack is optimized for building a production-ready food delivery platform specifically tailored for the Ghanaian market with support for local payment methods, SMS verification, and real-time order tracking.
