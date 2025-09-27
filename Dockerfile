# Build stage
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install git (if needed for modules)
RUN apk add --no-cache git

# Copy go mod files (if you have them, otherwise they'll be created)
COPY go.* ./

# Copy source code
COPY . .

# Initialize go module if not exists
RUN if [ ! -f go.mod ]; then go mod init gohttp-mock; fi

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o gohttp-mock .

# Runtime stage
FROM alpine:3.18

# Install ca-certificates for HTTPS calls and curl for health checks
RUN apk --no-cache add ca-certificates curl

# Create non-root user for security
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/gohttp-mock /app/gohttp-mock

# Change ownership to non-root user
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 9999

# Add health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:9999${CONTEXT_PATH:-/gohttp-mock}/health || exit 1

# Set default environment variables
ENV CONTEXT_PATH="/gohttp-mock"
ENV PORT="9999"

# Add labels for better container management
LABEL maintainer="your-team@company.com"
LABEL version="1.0.0"
LABEL description="GoHTTP Mock Server - HTTP Testing & Chaos Engineering Tool"
LABEL org.opencontainers.image.source="https://github.com/yourorg/gohttp-mock"

# Run the application
CMD ["./gohttp-mock"]