# Standalone multi-stage build hardened for RKE2 (non-root numeric UID, static binary)
FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /bin/internal-iam-service ./cmd/api

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 -g '' appuser
USER 10001:10001
COPY --from=builder /bin/internal-iam-service /bin/internal-iam-service
EXPOSE 8087
ENTRYPOINT ["/bin/internal-iam-service"]
