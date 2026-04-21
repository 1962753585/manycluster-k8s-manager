FROM golang:1.22-bookworm AS builder

WORKDIR /src
COPY backend/go.mod backend/go.sum* ./backend/
WORKDIR /src/backend
RUN go mod download

WORKDIR /src
COPY backend ./backend
WORKDIR /src/backend
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/mcm-server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=builder /out/mcm-server /app/mcm-server
COPY backend/static /app/static

ENV APP_ADDR=:8080 \
    APP_ENV=production \
    SQLITE_PATH=/data/manyclustermanager.db \
    LOG_LEVEL=info \
    FRONTEND_DIST=/app/static

VOLUME ["/data"]
EXPOSE 8080

ENTRYPOINT ["/app/mcm-server"]
