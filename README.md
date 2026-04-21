# K8s ManyClusterManager

Lightweight multi-cluster Kubernetes web console focused on the most common `kubectl` workflows only.

## Scope

- Manage existing clusters only
- Cluster onboarding, status, and overview
- Namespace CRUD and deletion risk review
- Core workload operations
- Services, ConfigMaps, Secrets, PVCs
- YAML apply, format, and export
- Docker and Docker Compose standalone deployment

## Non-Goals

- CI/CD, image registry, or pipeline features
- Metrics, log aggregation, or alerting platforms
- Fine-grained RBAC or organization management
- Cluster lifecycle management
- Batch operations or force delete

## Tech Stack

- Backend: Go 1.22+, Gin, `client-go`, SQLite, Zap
- Frontend: React 18, TypeScript, Vite, Ant Design 5, Zustand
- Deployment: single binary + static frontend assets, Docker, Docker Compose

## Local Development

### Backend

```bash
cd backend
export ENCRYPTION_KEY_HEX=0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
export ENCRYPTION_KEY_VERSION=v1
export SQLITE_PATH=./data/manyclustermanager.db
GOPROXY=https://goproxy.cn,direct go test ./...
go run ./cmd/server
```

### Frontend

```bash
cd frontend
npm install
npm run build
npm run dev
```

## Docker Compose

```bash
cp .env.compose.example .env.compose
docker compose --env-file .env.compose up --build
```

## Release Build

```bash
./scripts/build-release.sh
```

## Validation Status

- Backend tests: `GOPROXY=https://goproxy.cn,direct go test ./...`
- Frontend build: `npm run build`

## Specification Docs

- `specs/001-multicluster-mvp/spec.md`
- `specs/001-multicluster-mvp/plan.md`
- `specs/001-multicluster-mvp/tasks.md`
