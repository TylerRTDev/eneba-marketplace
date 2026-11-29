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
RUN go build -o /app/server ./cmd/server

# ---- Runtime Stage ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=backend-builder /app/server /server
COPY --from=frontend-builder /build/dist /frontend-dist
EXPOSE 8080
ENV FRONTEND_DIST=/frontend-dist
CMD ["/server"]