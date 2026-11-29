# ---- Build Stage (Go backend) ----
FROM golang:1.24-alpine AS builder
WORKDIR /build
COPY backend/ .
RUN go build -o /app/server ./cmd/server

# ---- Runtime Stage ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/server /server
EXPOSE 8080
CMD ["/server"]