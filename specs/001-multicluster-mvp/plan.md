# Implementation Plan: K8s ManyClusterManager MVP

**Branch**: `[001-multicluster-mvp]` | **Date**: 2026-04-21 | **Spec**: [/Users/lixin/Desktop/ai_project/k8s-manyclustermanager/specs/001-multicluster-mvp/spec.md](/Users/lixin/Desktop/ai_project/k8s-manyclustermanager/specs/001-multicluster-mvp/spec.md)
**Input**: Feature specification from `/specs/001-multicluster-mvp/spec.md`

**Note**: This file is filled in by the `/speckit.plan` workflow.

## Summary

Build a lightweight multi-cluster Kubernetes web console that replaces the most
common `kubectl` workflows for existing clusters only: cluster onboarding,
namespace management, core workload operations, supporting resources, YAML
apply/export, and consistent global context switching. The implementation uses a
React 18 + TypeScript frontend and a Go 1.22+ backend that acts as a thin
Kubernetes API proxy via `client-go`, while SQLite stores only platform-owned
metadata such as encrypted cluster credentials, cluster aliases/tags, status
snapshots, and operator preferences.

## Technical Context

**Language/Version**: Go 1.22+ (backend), TypeScript on React 18 (frontend)  
**Primary Dependencies**: Gin, `k8s.io/client-go`, SQLite 3, Zap, AES-256-GCM,
React Router v6, Ant Design 5, Axios, Zustand, Monaco Editor  
**Storage**: SQLite 3 for platform metadata only; Kubernetes resources are read
and mutated live through Kubernetes APIs and are not persisted locally  
**Testing**: `go test`, frontend component tests, backend API integration tests,
OpenAPI contract validation, and compatibility checks against Kubernetes 1.28-1.36  
**Target Platform**: Linux-hosted web application for operators and developers
managing existing Kubernetes clusters  
**Project Type**: Frontend + backend web application with a single-binary
distribution option, Docker packaging, and Docker Compose standalone deployment  
**Performance Goals**: Cluster and resource list views should return visible
results quickly enough to support day-to-day operator workflows; logs and YAML
apply feedback should stream progressively instead of waiting for full completion  
**Constraints**: Must obey constitution red lines, require explicit confirmation
for state-changing operations, encrypt credentials at rest, expose a RESTful API,
and maintain consistent behavior for Kubernetes 1.28-1.36  
**Scale/Scope**: MVP targets a small operations team managing dozens of clusters
and standard namespace-scoped resources from a single application instance

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- Pass: scope is limited to replacing common `kubectl` workflows for existing
  clusters.
- Pass: no CI/CD, image registry, metrics, log aggregation platform, alerting,
  fine-grained RBAC, cluster lifecycle, Ingress, PV, deep Node management, bulk
  operations, or force delete capability is designed.
- Pass: mandated stack is preserved with Go 1.22+, React 18 + TypeScript,
  `k8s.io/client-go`, and RESTful APIs.
- Pass: cluster credentials are encrypted at rest with AES-256-GCM and never
  stored in plaintext.
- Pass: all create, update, scale, restart, rollback, YAML apply, and delete
  operations require explicit confirmation with cluster and namespace context.
- Pass: design includes global cluster/namespace switching, clear loading states,
  and explicit success/failure feedback.
- Pass: compatibility strategy is documented for Kubernetes 1.28-1.36.
- Pass: deployment scope remains lightweight and does not add non-MVP platform
  services; Docker Compose is used only as a standalone deployment convenience.

## Project Structure

### Documentation (this feature)

```text
specs/001-multicluster-mvp/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── openapi.yaml
└── tasks.md
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │   ├── middleware/
│   │   ├── response/
│   │   └── router/
│   ├── cluster/
│   │   ├── credentials/
│   │   ├── health/
│   │   └── registry/
│   ├── config/
│   ├── kubernetes/
│   │   ├── clients/
│   │   ├── logs/
│   │   ├── resources/
│   │   ├── yamlapply/
│   │   └── versioning/
│   ├── persistence/
│   │   ├── migrations/
│   │   ├── models/
│   │   └── repositories/
│   ├── security/
│   │   ├── crypto/
│   │   ├── validation/
│   │   └── transport/
│   └── service/
│       ├── clusters/
│       ├── namespaces/
│       ├── workloads/
│       ├── resources/
│       └── platform/
├── pkg/
│   └── contract/
├── static/
└── tests/
    ├── contract/
    ├── integration/
    └── unit/

frontend/
├── public/
├── src/
│   ├── app/
│   ├── components/
│   │   ├── layout/
│   │   ├── tables/
│   │   ├── forms/
│   │   ├── feedback/
│   │   └── yaml/
│   ├── features/
│   │   ├── clusters/
│   │   ├── namespaces/
│   │   ├── workloads/
│   │   ├── resources/
│   │   ├── yaml-center/
│   │   └── platform/
│   ├── hooks/
│   ├── pages/
│   ├── router/
│   ├── services/
│   ├── store/
│   ├── styles/
│   ├── types/
│   └── utils/
└── tests/
    ├── component/
    ├── integration/
    └── e2e/
```

**Structure Decision**: Use a dedicated `backend/` and `frontend/` split to keep
the REST boundary explicit while still supporting single-binary deployment by
embedding built frontend assets into the backend at release time.

## Complexity Tracking

No constitution violations require justification at this stage.
