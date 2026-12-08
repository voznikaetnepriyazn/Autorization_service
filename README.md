# Authorization Service

## Overview

The **Authorization Service** is a part of BuyerApp. This microservice responsible for user authentication and authorization. It provides gRPC-based APIs for user registration, login, token validation, and admin role checking. The service uses PostgreSQL for data persistence, JWT for authentication, and follows a clean architecture with separated concerns.

## Architecture

The project follows a Clean Architecture pattern with the following layers:

- **`cmd/sso/`** - Main entry point that initializes the application, configures logging, connects to the database, and starts the gRPC server.
- **`internal/app/`** - Application initialization with `InitApp` function and gRPC app setup.
- **`internal/config/`** - Configuration loading from environment variables using `cleanenv` and `godotenv`.
- **`internal/domain/models/`** - Data models (`User`, `App`) representing the core business entities.
- **`internal/storage/``** - Storage interfaces (`UserSaver`, `UserProvider`, `AppProvider`) defining data access contracts.
- **`internal/storage/postgresql/`** - PostgreSQL implementation of the storage interfaces.
- **`internal/services/auth/`** - Core business logic for authentication: login, registration, token validation, and admin checks.
- **`internal/grpc/auth/`** - gRPC service implementation that exposes auth methods via the gRPC interface.
- **`internal/interceptor/`** - gRPC middleware interceptors (auth, rate limiting, validation).
- **`internal/lib/jwt/`** - JWT token creation and validation utilities.
- **`internal/lib/sl/`** - Helper functions for structured logging with `slog`.

## Features

- User registration with bcrypt password hashing
- User login with credential validation
- JWT token generation and validation
- Admin role checking
- gRPC API for all auth operations
- Environment-based configuration (local/dev/prod)
- Database schema migrations using `golang-migrate`
- Graceful shutdown support

## Project Structure

```
Autorization_service/
├── cmd/              # Entry points
│   ├── migrator/     # Database migration tool
│   └── sso/          # Main service entry point
├── Dockerfile        # Multi-stage Docker build configuration
├── .env              # Environment variables template
├── go.mod            # Go module dependencies
├── go.sum          # Go module checksums
├── migrations/       # SQL database migrations
│   └── 1_init.up.sql     # Initial schema migration
│   └── 1_init.down.sql   # Rollback migration
└── internal/         # Source code
    ├── app/          # Application initialization
    ├── config/       # Configuration types and loading
    ├── domain/       # Domain models
    ├── grpc/         # gRPC service definitions
    ├── services/     # Business logic services
    ├── storage/      # Storage interfaces and implementations
    └── lib/          # Libraries (JWT, slog helpers)
```

## Prerequisites

- Go 1.25.4 or higher
- PostgreSQL database
- Docker (optional, for containerized deployment)

## Configuration

The service is configured via environment variables (see `.env` file):

| Variable | Description | Default |
|---|---|---|
| `APP_ENV` | Application environment (`local`, `dev`, `prod`) | `local` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `sveta123` |
| `DB_NAME` | Database name | `autorization` |
| `DB_SSLMODE` | SSL mode | `disable` |
| `APP_GRPC_PORT` | gRPC server port | `44044` |
| `APP_GRPC_TIMEOUT` | gRPC timeout | `10h` |
| `JWT_SECRET` | Secret key for JWT signing (required) | - |
| `JWT_TOKEN_TTL` | JWT access token TTL | `1h` |
| `JWT_REFRESH_TTL` | JWT refresh token TTL | `720h` |

## Installation & Running

### Local Development

1. Clone the repository and navigate to the service directory
2. Install dependencies:
   ```bash
   go mod download
   ```
3. Set up environment variables by copying `.env` or setting the variables directly
4. Run the service:
   ```bash
   go run ./cmd/sso
   ```

### Database Migrations

The service uses `golang-migrate` for database migrations. To run migrations:

```bash
# Build the migrator
go run ./cmd/migrator --storage-path "postgresql://user:password@host:port/dbname?sslmode=disable" --migration-path "migrations"

# Or apply up migrations
go run ./cmd/migrator --storage-path "postgresql://user:password@host:port/dbname?sslmode=disable" --migration-path "migrations" up
```

### Docker

Build and run using Docker:

```bash
docker build -t authorization-service .
docker run -p 44044:44044 --env-file .env authorization-service
```

## API (gRPC)

The service exposes the following gRPC methods:

### `Login`
- Request: email, password, app_id
- Response: JWT token

### `Register`
- Request: email, password
- Response: user ID

### `IsAdmin`
- Request: user_id
- Response: boolean indicating if user is admin

### `ValidateToken`
- Request: token string
- Response: user ID, email, role

## gRPC Interceptors

The service includes three middleware interceptors that can be chained together for authentication, rate limiting, and proto message validation:

### AuthInterceptor (`internal/interceptor/auth.go`)
- Extracts JWT token from gRPC metadata `authorization` header
- Validates token signature and extracts user info (user_id, email, role)
- Attaches `AuthInfo` to context for downstream handlers
- Supports admin role detection
- Can be configured with rate limiting

### RateLimiter (`internal/interceptor/limiter/rate_limiter.go`)
- Token bucket rate limiting using `golang.org/x/time/rate`
- Configurable requests per second (rps) and burst size
- Protects against abuse and DoS attacks

### ValidationInterceptor (`internal/interceptor/validate/validation.go`)
- Proto message validation using `buf.build/go/protovalidate`
- Validates gRPC request messages against proto annotations
- Provides options: `WithSkipNull`, `WithSkipUndefined`, `WithMessage`

### Chaining Interceptors

Interceptors can be chained using the `Chain` function:

```go
interceptors := interceptor.Chain(
    interceptor.AuthInterceptor(cfg.JWT_SECRET, 10, 100),
    interceptor.ValidationInterceptor(log),
)
```

## Development

### Adding New Functionality

1. Define the storage interface in `internal/storage/`
2. Implement the interface in `internal/storage/postgresql/`
3. Add business logic in `internal/services/auth/`
4. Implement the gRPC handler in `internal/grpc/auth/`
5. Update the proto definition if needed

### Logging

The service uses `log/slog` with environment-aware configuration:
- `local`: Text handler with Debug level
- `dev`: JSON handler with Debug level
- `prod`: JSON handler with Info level

