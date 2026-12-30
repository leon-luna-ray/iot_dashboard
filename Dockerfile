# 1. Build the Vue app (Vite writes to ../backend/public/dist)
FROM node:22-alpine AS frontend
RUN npm install -g pnpm@9
WORKDIR /app/frontend
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm run build

# 2. Build the Go server with the Vue app embedded
FROM golang:1.26-alpine AS backend
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /app/backend/public/dist ./public/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /iot_dashboard . && mkdir /data

# 3. Small runtime image: CA certificates, time zones and a non-root user
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend /iot_dashboard /iot_dashboard
COPY --from=backend --chown=nonroot:nonroot /data /data
ENV DATA_DIR=/data
VOLUME /data
EXPOSE 9090
ENTRYPOINT ["/iot_dashboard"]
