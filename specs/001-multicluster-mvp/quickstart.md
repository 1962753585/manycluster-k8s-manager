# Quickstart: K8s ManyClusterManager MVP

## Local Development

### Prerequisites

- Go 1.22+
- Node.js 20+
- npm 10+
- SQLite 3
- Docker Desktop or compatible container runtime
- Docker Compose v2
- Access to at least one Kubernetes 1.28-1.36 cluster for integration testing

### 1. Prepare environment

Create `.env.local` for backend development:

```bash
APP_ADDR=:8080
APP_ENV=development
SQLITE_PATH=./data/manyclustermanager.db
ENCRYPTION_KEY_HEX=<64 hex chars>
LOG_LEVEL=debug
FRONTEND_DIST=./frontend/dist
```

Rules:

- `ENCRYPTION_KEY_HEX` must be a 32-byte AES key encoded as 64 hex characters.
- The SQLite file path must point to a writable directory.
- Never commit real credentials or `.env.local`.

### 2. Start frontend development server

```bash
cd frontend
npm install
npm run dev
```

Expected default URL: `http://localhost:5173`

### 3. Start backend API server

```bash
cd backend
GOPROXY=https://goproxy.cn,direct go mod tidy
go run ./cmd/server
```

Expected default URL: `http://localhost:8080`

### 4. Run tests

Backend:

```bash
cd backend
GOPROXY=https://goproxy.cn,direct go test ./...
```

Frontend:

```bash
cd frontend
npm run build
```

Contract validation:

```bash
cd specs/001-multicluster-mvp/contracts
# validate openapi.yaml with your preferred OpenAPI validator
```

### 5. Build production assets

```bash
cd frontend
npm run build

cd ../backend
go build -o bin/manyclustermanager ./cmd/server
```

The backend binary serves the frontend files from `frontend/dist` during local
packaging or from embedded assets in release builds.

## Production Deployment

### Single-binary deployment

1. Build frontend assets with `npm run build`.
2. Build the Go server binary.
3. Provision a writable directory for:
   - SQLite database file
   - encryption key file or environment-based key injection
   - application logs if file logging is enabled
4. Set environment variables:

```bash
APP_ADDR=:8080
APP_ENV=production
SQLITE_PATH=/var/lib/manyclustermanager/data.db
ENCRYPTION_KEY_HEX=<64 hex chars>
LOG_LEVEL=info
FRONTEND_DIST=./frontend/dist
```

5. Start the binary behind a reverse proxy if TLS termination is external:

```bash
./manyclustermanager
```

### Docker deployment

Example runtime flow:

```bash
docker build -t manyclustermanager:latest .

docker run -d \
  --name manyclustermanager \
  -p 8080:8080 \
  -e APP_ADDR=:8080 \
  -e APP_ENV=production \
  -e SQLITE_PATH=/data/data.db \
  -e ENCRYPTION_KEY_HEX=<64 hex chars> \
  -e LOG_LEVEL=info \
  -v $(pwd)/data:/data \
  manyclustermanager:latest
```

### Docker Compose deployment

Provide a standalone deployment file at repository root:

```bash
docker compose --env-file .env.compose.example config
cp .env.compose.example .env.compose
docker compose --env-file .env.compose up -d --build
```

Compose requirements:

- mount a persistent host volume for the SQLite database
- inject `ENCRYPTION_KEY_HEX` from environment variables or a local env file
- expose the application on a single HTTP port
- avoid hard-coding secrets inside `docker-compose.yml`

Recommended runtime structure:

```text
.
├── docker-compose.yml
├── .env.compose
└── data/
```

### Operational notes

- Back up the SQLite database and encryption key together; one without the other
  is not enough for disaster recovery.
- Rotate the AES key by writing a new `key_version`, re-encrypting stored
  payloads, and keeping a controlled migration path.
- Use HTTPS or trusted internal TLS termination in front of the application.
- For MVP, deploy as a single instance. Horizontal expansion is possible later
  once SQLite is replaced and shared key management is introduced.

## Validation Record

Validated on `2026-04-21` against the current repository state:

- Backend verification passed with `GOPROXY=https://goproxy.cn,direct go test ./...`.
- Frontend verification passed with `npm run build`.
- Docker Compose verification passed with `docker compose --env-file .env.compose.example config`.

Observed notes:

- `docker compose config` without `--env-file` fails because `.env.compose` is intentionally not committed.
- The frontend currently does not define an `npm test` script, so build validation is the available frontend gate in this repository state.

## Manual Verification Checklist

- Add a cluster via kubeconfig.
- Add a cluster via API server + Token.
- Mark one cluster offline and confirm resource actions are blocked.
- Create, edit, and delete a namespace with resource-count confirmation.
- Scale, restart, rollback, and delete a supported workload.
- Create and edit a Service, ConfigMap, Secret, and PVC.
- Stream Pod logs.
- Apply a YAML document and export a cleaned YAML document.
- Switch global cluster and namespace context from the top navigation.
