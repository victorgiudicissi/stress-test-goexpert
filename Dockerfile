# Multi-stage build for a small static CLI binary
FROM golang:1.25-alpine AS builder
WORKDIR /src

# Cache deps
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o /app/stress-cli ./cmd/cli

# Final image
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/stress-cli /usr/local/bin/stress-cli
ENTRYPOINT ["/usr/local/bin/stress-cli"]
