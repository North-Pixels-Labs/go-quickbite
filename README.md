# QuickBite - Food Delivery Platform

A comprehensive food delivery platform built with Go, designed specifically for the Ghanaian market with support for mobile money payments, SMS OTP verification, and real-time order tracking.

## Features

- Multi-user system (Customers, Restaurant Owners, Staff, Riders, Super Admin)
- Email & Phone OTP verification
- JWT authentication
- Ghana mobile money integration (MTN, Vodafone, Airtel)
- Real-time order tracking
- Geospatial delivery zones
- Restaurant and menu management

## Tech Stack

- **Framework**: Gin
- **Database**: PostgreSQL with GORM
- **Authentication**: JWT
- **Payments**: Paystack
- **SMS**: Arkesel
- **Caching**: Redis

## Getting Started

### Prerequisites

- Go 1.25+
- PostgreSQL 14+
- Redis (optional, for caching)

### Installation

1. Clone the repository
```bash
git clone https://github.com/North-Pixels-Labs/quick-bite.git
cd quick-bite
```

2. Install dependencies
```bash
go mod download
```

3. Set up environment variables
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. Configure email provider (choose one):

**Option A: SMTP (Gmail - Recommended for Development)**
```env
EMAIL_PROVIDER=smtp
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
```
See [Email Setup Guide](docs/email-setup-guide.md) for detailed instructions.

**Option B: SendGrid (Recommended for Production)**
```env
EMAIL_PROVIDER=sendgrid
SENDGRID_API_KEY=your-sendgrid-api-key
```

5. Create PostgreSQL database
```bash
createdb quickbite_db
```

6. Run the application
```bash
go run cmd/main.go
```

The server will start on `http://localhost:8080`

### Health Check

```bash
curl http://localhost:8080/health
```

## Project Structure

```
quick-bite/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── api/
│   │   ├── handlers/           # HTTP request handlers
│   │   ├── middleware/         # Auth, CORS, logging
│   │   └── routes/             # Route definitions
│   ├── config/                 # Configuration management
│   ├── database/               # Database connection & migrations
│   ├── domain/
│   │   ├── models/             # Database models
│   │   └── repositories/       # Data access layer
│   ├── services/               # Business logic
│   │   ├── auth/               # Authentication
│   │   ├── payment/            # Paystack integration
│   │   └── notification/       # SMS, email, push
│   └── utils/                  # Helper functions
├── docs/                       # Documentation
├── migrations/                 # Database migrations
└── .env                        # Environment variables
```

## Development

### Running Migrations

Migrations run automatically on startup. To add new migrations, update `internal/database/migrate.go`

### Adding New Models

1. Create model in `internal/domain/models/`
2. Add to `AutoMigrate()` in `internal/database/migrate.go`
3. Create repository in `internal/domain/repositories/`

## API Documentation

Coming soon...

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is proprietary and confidential.

## Contact

North Pixels Labs - [contact@northpixels.com](mailto:contact@northpixels.com)
