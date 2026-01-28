# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/build/go-fiber-starter ./cmd/main.go

# Final stage
FROM alpine:3.19

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/build/go-fiber-starter .

# Copy migrations
COPY --from=builder /app/internal/database/migrations ./internal/database/migrations

# Copy config files
COPY --from=builder /app/.env.example ./.env

# Expose port
EXPOSE 3000

# Run the application
CMD ["./go-fiber-starter"]
