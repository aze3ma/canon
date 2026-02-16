# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /build

# Copy dependency files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o canon ./cmd/canon

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Create non-root user
RUN addgroup -g 1000 canon && \
    adduser -D -u 1000 -G canon canon

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/canon /app/canon

# Change ownership to non-root user
RUN chown -R canon:canon /app

# Switch to non-root user
USER canon

ENTRYPOINT ["./canon"]
