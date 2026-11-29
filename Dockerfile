# ---- Build Frontend ----
FROM node:22-alpine AS frontend-builder
WORKDIR /build
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ .
RUN npm run build

# ---- Build Go Backend ----
FROM golang:1.24-alpine AS backend-builder
WORKDIR /build
COPY backend/ .
RUN go build -o /app/server ./cmd/server && \
    go build -o /app/migrate ./cmd/migrate && \
    go build -o /app/seed ./cmd/seed

# ---- Runtime Stage ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=backend-builder /app/server /server
COPY --from=backend-builder /app/migrate /migrate
COPY --from=backend-builder /app/seed /seed
COPY --from=backend-builder /build/migrations /migrations
COPY --from=frontend-builder /build/dist /frontend-dist
WORKDIR /
EXPOSE 8080
ENV FRONTEND_DIST=/frontend-dist
CMD ["/server"]