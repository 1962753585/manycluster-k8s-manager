# k8s-manyclustermanager Development Guidelines

Auto-generated from all feature plans. Last updated: 2026-04-21

## Active Technologies

- Go 1.22+ (backend), TypeScript on React 18 (frontend) + Gin, `k8s.io/client-go`, SQLite 3, Zap, AES-256-GCM, (main)

## Project Structure

```text
backend/
frontend/
tests/
```

## Commands

npm test && npm run lint

## Code Style

Go 1.22+ (backend), TypeScript on React 18 (frontend): Follow standard conventions

## Recent Changes

- main: Added Go 1.22+ (backend), TypeScript on React 18 (frontend) + Gin, `k8s.io/client-go`, SQLite 3, Zap, AES-256-GCM,

<!-- MANUAL ADDITIONS START -->
- Collaboration rule: when a user request contains multiple independent or parallelizable tasks, prefer spawning subagents to handle sidecar work in parallel while the main agent keeps the critical path moving.
<!-- MANUAL ADDITIONS END -->
