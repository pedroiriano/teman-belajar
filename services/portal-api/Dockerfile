FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS builder

WORKDIR /app

# Download dependencies
COPY go.mod go.sum ./
RUN GOPROXY=https://proxy.golang.org GOTOOLCHAIN=local go mod download

# Copy source code
COPY . .

# Build the main API binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/portal-api ./cmd/api
# Build the migration runner
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/portal-migrate ./cmd/migrate
# Build the portal CLI
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/portal-cli ./cmd/portal-cli

FROM alpine:3.24.4@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

WORKDIR /app

# Add runtime dependencies and enforce the fixed OpenSSL packages.
RUN apk add --no-cache --upgrade \
    'libcrypto3>=3.5.8-r0' \
    'libssl3>=3.5.8-r0' \
    ca-certificates \
    tzdata
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
RUN chown -R appuser:appgroup /app

COPY --from=builder /app/portal-api .
COPY --from=builder /app/portal-migrate .
COPY --from=builder /app/portal-cli .
COPY --from=builder /app/migrations ./migrations

USER appuser

EXPOSE 8080

CMD ["./portal-api"]
