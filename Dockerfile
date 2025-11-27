FROM golang:1.21-alpine

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build all services
RUN go build -o auth-service ./cmd/auth
RUN go build -o booking-service ./cmd/booking  
RUN go build -o notification-service ./cmd/notification

EXPOSE 8001 8002

# Default command (can be overridden in docker-compose)
CMD ["./auth-service"]