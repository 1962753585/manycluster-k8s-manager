# Quickstart: K8s ManyClusterManager MVP

## Local Development

### Prerequisites

- Go 1.22+
- Node.js 20+
- npm 10+
- SQLite 3
- Docker Desktop or compatible container runtime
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
go mod tidy
go run ./cmd/server
```

Expected default URL: `http://localhost:8080`

### 4. Run tests

Backend:

```bash
cd backend
go test ./...
```

Frontend:

```bash
cd frontend
npm test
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

### Operational notes

- Back up the SQLite database and encryption key together; one without the other
  is not enough for disaster recovery.
- Rotate the AES key by writing a new `key_version`, re-encrypting stored
  payloads, and keeping a controlled migration path.
- Use HTTPS or trusted internal TLS termination in front of the application.
- For MVP, deploy as a single instance. Horizontal expansion is possible later
  once SQLite is replaced and shared key management is introduced.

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
