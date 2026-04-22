FROM golang:1.23-bookworm AS builder

WORKDIR /src
ENV GOPROXY=https://goproxy.cn,direct
COPY backend/go.mod backend/go.sum* ./backend/
WORKDIR /src/backend
RUN go mod download

WORKDIR /src
COPY backend ./backend
WORKDIR /src/backend
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/mcm-server ./cmd/server

FROM node:20-bookworm-slim AS frontend-builder

WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend ./
RUN npm run build

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /out/mcm-server /app/mcm-server
COPY --from=frontend-builder /src/frontend/dist /app/static

ENV APP_ADDR=:8080 \
    APP_ENV=production \
    SQLITE_PATH=/data/manyclustermanager.db \
    LOG_LEVEL=info \
    FRONTEND_DIST=/app/static

VOLUME ["/data"]
EXPOSE 8080

ENTRYPOINT ["/app/mcm-server"]
