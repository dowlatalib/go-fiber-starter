# Go Fiber Starter

A production-ready Go boilerplate with **Fiber**, **PostgreSQL (pgx)**, **SQLC**, **Viper**, **Sanctum-like Authentication**, **Migrations**, **Atomic Transactions**, **Redis Stream Events**, and **Minio File Storage**.

## 🚀 Features

| Feature | Description |
|---------|-------------|
| **Fiber v2** | Fast HTTP framework |
| **PostgreSQL + pgx/v5** | High-performance database driver |
| **SQLC** | Type-safe SQL code generation |
| **Viper** | Configuration management |
| **Sanctum-like Auth** | Token-based authentication (plain + hashed) |
| **golang-migrate** | Database migrations |
| **Atomic Transactions** | Clean transaction handling pattern |
| **Redis Stream** | Event producer/consumer with Redis Streams |
| **Minio** | S3-compatible file storage |
| **Repository Pattern** | Clean architecture with separation of concerns |
| **Docker** | Containerized development environment |

## 📁 Project Structure

```
go-fiber-starter/
├── cmd/
│   └── main.go                 # Application entry point
├── config/
│   └── config.go               # Viper configuration
├── internal/
│   ├── database/
│   │   ├── database.go         # PostgreSQL connection
│   │   ├── redis.go            # Redis connection
│   │   ├── migrations/         # SQL migration files
│   │   ├── queries/            # SQLC query files
│   │   └── sqlc/               # Generated SQLC code
│   ├── domain/
│   │   ├── entity/             # Domain entities
│   │   └── repository/         # Repository layer
│   ├── event/
│   │   ├── event.go            # Event types and interfaces
│   │   ├── producer.go         # Redis Stream producer
│   │   ├── consumer.go         # Redis Stream consumer
│   │   ├── dispatcher.go       # Event dispatcher
│   │   └── handlers.go         # Example event handlers
│   ├── handler/                # HTTP handlers (controllers)
│   ├── middleware/             # Fiber middlewares
│   ├── service/                # Business logic layer
│   └── storage/
│       ├── storage.go          # Storage interface
│       └── minio.go            # Minio implementation
├── pkg/
│   ├── hash/                   # Password hashing utilities
│   ├── response/               # HTTP response helpers
│   ├── token/                  # Token generation (Sanctum-like)
│   └── validator/              # Request validation
├── .air.toml                   # Hot reload config
├── .env.example                # Environment variables template
├── docker-compose.yml          # Docker services (PostgreSQL, Redis, Minio)
├── Dockerfile                  # Container build
├── Makefile                    # Common commands
├── sqlc.yaml                   # SQLC configuration
└── go.mod                      # Go modules
```

## 🛠 Installation

### Prerequisites

- Go 1.22+
- PostgreSQL 13+
- Redis 7+
- Minio (or Docker)

### Quick Start

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/go-fiber-starter.git
cd go-fiber-starter
```

2. **Install dependencies**
```bash
go mod download
```

3. **Install development tools**
```bash
make install-tools
```

4. **Setup environment**
```bash
cp .env.example .env
# Edit .env with your configuration
```

5. **Start all services** (PostgreSQL, Redis, Minio)
```bash
docker-compose up -d
```

6. **Run migrations**
```bash
make migrate-up
```

7. **Run the application**
```bash
make run
# Or with hot reload:
make dev
```

## 🔐 Authentication (Sanctum-like)

### How it works

1. **Token Generation**: Format `{uuid}|{random_string}`
2. **Token Storage**: SHA256 hashed before storing
3. **Token Validation**: Incoming tokens hashed and compared
4. **Token Abilities**: Fine-grained access control with scopes

### Auth Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register a new user |
| POST | `/api/v1/auth/login` | Login and get access token |
| POST | `/api/v1/auth/logout` | Logout (revoke current token) |
| POST | `/api/v1/auth/logout-all` | Logout from all devices |

## 📂 File Storage (Minio)

### Features
- S3-compatible object storage
- Presigned URLs for direct upload/download
- File streaming
- Image upload with validation
- Automatic bucket creation

### File Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/files/upload` | Upload a file |
| POST | `/api/v1/files/upload/image` | Upload an image (with validation) |
| GET | `/api/v1/files/download` | Download a file |
| GET | `/api/v1/files/stream` | Stream a file (for viewing) |
| GET | `/api/v1/files/presigned` | Get presigned download URL |
| GET | `/api/v1/files/presigned/upload` | Get presigned upload URL |
| GET | `/api/v1/files/info` | Get file information |
| GET | `/api/v1/files/` | List files |
| DELETE | `/api/v1/files/` | Delete a file |

### Example: Upload a file
```bash
curl -X POST http://localhost:3000/api/v1/files/upload \
  -H "Authorization: Bearer {your-token}" \
  -F "file=@/path/to/file.pdf" \
  -F "folder=documents"
```

### Example: Get presigned URL
```bash
curl "http://localhost:3000/api/v1/files/presigned?object_name=documents/file.pdf" \
  -H "Authorization: Bearer {your-token}"
```

## 📨 Event System (Redis Stream)

### Architecture
```
[Service] → [Producer] → [Redis Stream] → [Consumer] → [Handlers]
```

### Available Event Types
- `user.created` - User registration
- `user.logged_in` - User login
- `file.uploaded` - File upload
- `notification.send` - Send notification
- `email.send` - Send email

### Publishing Events
```go
// Using the dispatcher
dispatcher.DispatchUserCreated(ctx, userID, name, email)
dispatcher.DispatchFileUploaded(ctx, filePayload)
dispatcher.DispatchNotification(ctx, userID, title, message, data)

// Or create custom events
event, _ := event.NewEvent(event.EventUserCreated, payload, metadata)
producer.Publish(ctx, event)

// Async publishing
producer.PublishAsync(event)
```

### Consuming Events
```go
// Register handlers
consumer.On(event.EventUserCreated, func(ctx context.Context, e *event.Event) error {
    var payload event.UserCreatedPayload
    e.ParsePayload(&payload)
    // Handle the event
    return nil
})

// Start consuming
consumer.Start(ctx)
```

### Event Structure
```json
{
  "id": "uuid",
  "type": "user.created",
  "payload": {
    "user_id": "uuid",
    "name": "John Doe",
    "email": "john@example.com"
  },
  "metadata": {
    "user_id": "uuid",
    "correlation_id": "uuid",
    "source": "auth-service"
  },
  "created_at": "2024-01-01T00:00:00Z"
}
```

## 💾 Database

### Migrations

```bash
make migrate-up          # Run all pending migrations
make migrate-down        # Rollback last migration
make migrate-create NAME=create_posts_table  # Create new migration
```

### SQLC

```bash
make sqlc        # Generate code from SQL queries
make sqlc-verify # Verify SQL queries
```

## 🔄 Atomic Transactions

```go
// Using WithTx for void operations
err := store.WithTx(ctx, func(q *sqlc.Queries) error {
    user, err := q.CreateUser(ctx, ...)
    if err != nil {
        return err // Rolls back
    }
    _, err = q.CreateToken(ctx, ...)
    return err // Commits if nil
})

// Using WithTxResult for operations that return values
result, err := repository.WithTxResult(store, ctx, func(q *sqlc.Queries) (*User, error) {
    return q.CreateUser(ctx, ...)
})
```

## 📝 Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_PORT` | HTTP port | 3000 |
| `DATABASE_URL` | PostgreSQL connection | - |
| `REDIS_HOST` | Redis host | localhost |
| `REDIS_PORT` | Redis port | 6379 |
| `MINIO_ENDPOINT` | Minio endpoint | localhost:9000 |
| `MINIO_ACCESS_KEY_ID` | Minio access key | minioadmin |
| `MINIO_SECRET_ACCESS_KEY` | Minio secret key | minioadmin |
| `MINIO_BUCKET_NAME` | Default bucket | uploads |
| `TOKEN_EXPIRATION` | Token validity | 168h (7 days) |

## 🐳 Docker

```bash
docker-compose up -d      # Start all services
docker-compose logs -f    # View logs
docker-compose down       # Stop all services
```

### Services
- **PostgreSQL**: localhost:5432
- **Redis**: localhost:6379
- **Minio Console**: localhost:9001 (minioadmin/minioadmin)
- **Minio API**: localhost:9000

## 🧪 Testing

```bash
make test           # Run all tests
make test-coverage  # Run with coverage
```

## 📚 Development Commands

```bash
make help           # Show all available commands
make build          # Build the application
make run            # Run the application
make dev            # Run with hot reload
make sqlc           # Generate SQLC code
make migrate-up     # Run migrations
make docker-up      # Start Docker containers
```

## 🏗 API Flow

```
Request → Middleware → Handler → Service → Repository → Database
                                    ↓
                              Event Dispatcher → Redis Stream → Consumer → Handler
                                    ↓
                              File Service → Minio Storage
```

## 📄 License

This project is licensed under the MIT License.

## 🙏 Acknowledgments

- [Fiber](https://gofiber.io/)
- [pgx](https://github.com/jackc/pgx)
- [sqlc](https://sqlc.dev/)
- [Redis](https://redis.io/)
- [Minio](https://min.io/)
- [Laravel Sanctum](https://laravel.com/docs/sanctum)
