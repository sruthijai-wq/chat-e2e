# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy go mod file
COPY go.mod ./

# Download all dependencies
RUN go mod download && go mod verify

# Copy the source code
COPY . .

# Generate go.sum if missing
RUN go mod tidy

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o server main.go

# Final stage
FROM alpine:latest

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/server .

# Copy static files
COPY --from=builder /app/static ./static

# Expose port 8080
EXPOSE 8080

# Run the binary
CMD ["./server"]
