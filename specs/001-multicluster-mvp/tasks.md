# Tasks: K8s ManyClusterManager MVP

**Input**: Design documents from `/specs/001-multicluster-mvp/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: Tests are not generated as standalone tasks in this MVP task list because the
feature spec did not explicitly require TDD. Validation is covered through task-level
implementation acceptance, contract validation, and quickstart verification.

**Organization**: Tasks are grouped by user story so each story can be implemented and
validated independently.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (`[US1]`, `[US2]`, etc.)
- Every task includes an exact file path

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialize the repository layout and core project tooling.

- [X] T001 Create backend module, frontend app, and shared directory skeleton in `backend/`, `frontend/`, and `backend/static/`
- [X] T002 [P] Initialize Go module, Gin server bootstrap, and build entrypoint in `backend/go.mod` and `backend/cmd/server/main.go`
- [X] T003 [P] Initialize Vite React application shell and package scripts in `frontend/package.json`, `frontend/vite.config.ts`, and `frontend/src/main.tsx`
- [X] T004 [P] Add backend configuration loading and environment templates in `backend/internal/config/config.go` and `.env.example`
- [X] T005 [P] Add frontend linting, formatting, and TypeScript config in `frontend/tsconfig.json`, `frontend/eslint.config.js`, and `frontend/.prettierrc`
- [X] T006 [P] Add Docker, Docker Compose, and release packaging scaffolding for single-binary deployment in `Dockerfile`, `docker-compose.yml`, and `scripts/build-release.sh`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Build the shared platform foundation required by all user stories.

**⚠️ CRITICAL**: No user story work should begin before this phase is complete.

- [X] T007 Implement SQLite connection, migration runner, and repository bootstrap in `backend/internal/persistence/sqlite.go` and `backend/internal/persistence/migrations/`
- [X] T008 [P] Implement AES-256-GCM encryption service and key-version handling in `backend/internal/security/crypto/aesgcm.go`
- [X] T009 [P] Implement platform data models and repositories for clusters, credentials, labels, snapshots, operations, and preferences in `backend/internal/persistence/models/` and `backend/internal/persistence/repositories/`
- [X] T010 [P] Implement client-go cluster registry, credential decryption, and lazy client creation in `backend/internal/cluster/registry/registry.go` and `backend/internal/kubernetes/clients/factory.go`
- [X] T011 [P] Implement shared cluster health and capability check services in `backend/internal/cluster/health/checker.go` and `backend/internal/service/clusters/capabilities.go`
- [X] T012 [P] Implement common API response envelope, request ID middleware, recovery, and error normalization in `backend/internal/api/response/response.go` and `backend/internal/api/middleware/`
- [X] T013 [P] Implement backend input validation and confirmation request helpers in `backend/internal/security/validation/` and `backend/internal/api/handlers/confirmations.go`
- [X] T014 [P] Implement top-level Gin router and route registration matching the OpenAPI contract in `backend/internal/api/router/router.go`
- [X] T015 [P] Implement frontend API client, error interceptor, and typed response helpers in `frontend/src/services/http.ts` and `frontend/src/types/api.ts`
- [X] T016 [P] Implement global Zustand app store for active cluster, namespace, search, and feedback state in `frontend/src/store/app-context.ts`
- [X] T017 [P] Implement base application shell, top navigation, route frame, and loading/feedback components in `frontend/src/app/App.tsx`, `frontend/src/components/layout/`, and `frontend/src/components/feedback/`
- [X] T018 [P] Implement OpenAPI-aligned client type definitions and API service stubs in `frontend/src/services/cluster-service.ts`, `frontend/src/services/resource-service.ts`, and `frontend/src/services/yaml-service.ts`
- [X] T019 Add frontend router, protected layout wiring, and cluster/namespace context refresh logic in `frontend/src/router/index.tsx` and `frontend/src/hooks/useContextRefresh.ts`

**Checkpoint**: Foundation ready for story-by-story implementation.

---

## Phase 3: User Story 1 - 接入并掌握集群状态 (Priority: P1) 🎯 MVP

**Goal**: Let users onboard existing clusters, validate connectivity, and monitor online/offline status safely.

**Independent Test**: Add a cluster by kubeconfig or API server + Token and verify the cluster list and overview reflect health, metadata, and disable/delete operations correctly.

- [X] T020 [P] [US1] Implement cluster credential payload parsing for kubeconfig contexts and token-based access in `backend/internal/cluster/credentials/parser.go`
- [X] T021 [P] [US1] Implement cluster onboarding service with health checks, metadata discovery, and encrypted credential persistence in `backend/internal/service/clusters/onboarding.go`
- [X] T022 [P] [US1] Implement cluster CRUD, enable/disable, recheck, and overview handlers in `backend/internal/api/handlers/clusters_handler.go`
- [X] T023 [US1] Register cluster routes and request schemas in `backend/internal/api/router/router.go` and `backend/pkg/contract/cluster_contract.go`
- [X] T024 [P] [US1] Implement cluster list, create, edit, and detail API clients in `frontend/src/services/cluster-service.ts`
- [X] T025 [P] [US1] Implement cluster onboarding form with kubeconfig upload, token mode, alias, labels, and remarks in `frontend/src/features/clusters/components/ClusterOnboardForm.tsx`
- [X] T026 [P] [US1] Implement cluster list page with status badges, counts, search, and disable/delete actions in `frontend/src/features/clusters/pages/ClusterListPage.tsx`
- [X] T027 [US1] Implement cluster overview page with nodes, namespaces, and core resource summary in `frontend/src/features/clusters/pages/ClusterOverviewPage.tsx`
- [X] T028 [US1] Implement cluster delete and disable confirmation modals with “platform only” safety copy in `frontend/src/features/clusters/components/ClusterActionModal.tsx`

**Checkpoint**: Users can onboard, inspect, disable, recheck, and remove managed clusters without touching the real cluster lifecycle.

---

## Phase 4: User Story 2 - 管理命名空间并评估删除风险 (Priority: P1)

**Goal**: Let users manage namespaces across clusters and see deletion risk before removal.

**Independent Test**: Create, edit, inspect, and delete a namespace while displaying labels, annotations, quota data, and core resource counts.

- [X] T029 [P] [US2] Implement namespace listing, create, update, delete, and overview services via client-go in `backend/internal/service/namespaces/service.go`
- [X] T030 [P] [US2] Implement namespace risk summary and quota aggregation helpers in `backend/internal/kubernetes/resources/namespaces.go`
- [X] T031 [P] [US2] Implement namespace API handlers and route bindings in `backend/internal/api/handlers/namespaces_handler.go`
- [X] T032 [P] [US2] Implement namespace API client methods in `frontend/src/services/namespace-service.ts`
- [X] T033 [P] [US2] Implement namespace list page with cluster switch integration and search in `frontend/src/features/namespaces/pages/NamespaceListPage.tsx`
- [X] T034 [P] [US2] Implement namespace create/edit drawer with labels and annotations editing in `frontend/src/features/namespaces/components/NamespaceFormDrawer.tsx`
- [X] T035 [P] [US2] Implement namespace overview page with resource summary and quota usage in `frontend/src/features/namespaces/pages/NamespaceOverviewPage.tsx`
- [X] T036 [US2] Implement namespace deletion confirmation modal with core resource counts and failure handling in `frontend/src/features/namespaces/components/DeleteNamespaceModal.tsx`

**Checkpoint**: Namespace CRUD and namespace risk-aware deletion are independently usable.

---

## Phase 5: User Story 3 - 统一管理核心工作负载 (Priority: P1)

**Goal**: Provide a unified interface for workload list, detail, Pod inspection, and common workload operations.

**Independent Test**: View workload lists and details in one namespace, inspect Pods/events/logs, and complete a scale or restart action successfully.

- [X] T037 [P] [US3] Implement workload query services for Deployment, StatefulSet, DaemonSet, Job, and CronJob in `backend/internal/service/workloads/query_service.go`
- [X] T038 [P] [US3] Implement workload mutation services for scale, restart, rollback, YAML update, and delete in `backend/internal/service/workloads/mutation_service.go`
- [X] T039 [P] [US3] Implement Pod detail, event aggregation, and log streaming services in `backend/internal/kubernetes/logs/stream.go` and `backend/internal/service/workloads/pod_service.go`
- [X] T040 [P] [US3] Implement workload and Pod handlers, including SSE log endpoint, in `backend/internal/api/handlers/workloads_handler.go` and `backend/internal/api/handlers/pods_handler.go`
- [X] T041 [P] [US3] Implement workload and Pod API clients in `frontend/src/services/workload-service.ts` and `frontend/src/services/pod-service.ts`
- [X] T042 [P] [US3] Implement unified workload list page with kind tabs, status filters, and search in `frontend/src/features/workloads/pages/WorkloadListPage.tsx`
- [X] T043 [P] [US3] Implement workload detail page with specs, Pod list, events, and action toolbar in `frontend/src/features/workloads/pages/WorkloadDetailPage.tsx`
- [X] T044 [P] [US3] Implement Pod detail page with status, log stream viewer, and events in `frontend/src/features/workloads/pages/PodDetailPage.tsx`
- [X] T045 [US3] Implement workload action modals for scale, restart, rollback, YAML edit, and delete with explicit target confirmation in `frontend/src/features/workloads/components/WorkloadActionModals.tsx`
- [X] T073 [US3] Upgrade workload YAML editing to Monaco-based direct resource editing with export-prefill and save-back flow in `frontend/src/features/workloads/components/WorkloadActionModals.tsx` and `frontend/src/components/yaml/YamlResourceEditorModal.tsx`

**Checkpoint**: Core workload operations provide the main kubectl-replacement value for the MVP.

---

## Phase 6: User Story 4 - 管理配套资源 (Priority: P2)

**Goal**: Manage Services, ConfigMaps, Secrets, and PVCs from the same namespace-scoped UI.

**Independent Test**: Create, inspect, edit, and delete a Service or ConfigMap, reveal Secret values on demand, and inspect PVC relationships.

- [X] T046 [P] [US4] Implement Service, ConfigMap, Secret, and PVC backend resource services in `backend/internal/service/resources/service_resources.go` and `backend/internal/kubernetes/resources/supporting_resources.go`
- [X] T047 [P] [US4] Implement supporting resource handlers and route bindings in `backend/internal/api/handlers/resources_handler.go`
- [X] T048 [P] [US4] Implement supporting resource API client methods in `frontend/src/services/resource-service.ts`
- [X] T049 [P] [US4] Implement Service list and detail pages with selector and Endpoint views in `frontend/src/features/resources/pages/ServicePages.tsx`
- [X] T050 [P] [US4] Implement ConfigMap and Secret list/detail pages with key-value and YAML editing in `frontend/src/features/resources/pages/ConfigResourcePages.tsx`
- [X] T051 [P] [US4] Implement Secret value reveal behavior limited to the active view session in `frontend/src/features/resources/components/SecretRevealPanel.tsx`
- [X] T052 [P] [US4] Implement PVC list and detail pages with capacity, storage class, and related Pod display in `frontend/src/features/resources/pages/PvcPages.tsx`
- [X] T053 [US4] Implement create/edit/delete drawers and confirmation flows for supporting resources in `frontend/src/features/resources/components/ResourceCrudModals.tsx`
- [X] T074 [US4] Add direct YAML editing flow for ConfigMap and Secret detail views using export and apply actions in `frontend/src/features/resources/pages/ConfigResourcePages.tsx` and `frontend/src/components/yaml/YamlResourceEditorModal.tsx`

**Checkpoint**: Supporting resources can be managed without falling back to kubectl for common cases.

---

## Phase 7: User Story 5 - 通过 YAML 原生操作资源 (Priority: P2)

**Goal**: Support native YAML-based apply, edit, format, import, and export workflows.

**Independent Test**: Apply a YAML manifest to a selected cluster/namespace and export a cleaned YAML manifest from any supported resource detail page.

- [X] T054 [P] [US5] Implement YAML parse, dry-run validate, apply, and export-cleaning backend services in `backend/internal/kubernetes/yamlapply/service.go` and `backend/internal/kubernetes/yamlapply/exporter.go`
- [X] T055 [P] [US5] Implement YAML apply/export API handlers in `backend/internal/api/handlers/yaml_handler.go`
- [X] T056 [P] [US5] Implement YAML apply/export client methods in `frontend/src/services/yaml-service.ts`
- [X] T057 [P] [US5] Integrate Monaco editor with syntax highlighting, formatting, and file import in `frontend/src/components/yaml/MonacoYamlEditor.tsx`
- [X] T058 [P] [US5] Implement YAML center page with cluster/namespace targeting, validation feedback, and apply result rendering in `frontend/src/features/yaml-center/pages/YamlCenterPage.tsx`
- [X] T059 [P] [US5] Implement reusable export YAML action for resource detail pages in `frontend/src/features/yaml-center/components/ExportYamlButton.tsx`
- [X] T060 [US5] Wire YAML export buttons into cluster resource detail views in `frontend/src/features/workloads/pages/WorkloadDetailPage.tsx` and `frontend/src/features/resources/pages/`

**Checkpoint**: Operators can move between UI-driven and YAML-driven workflows without leaving the platform.

---

## Phase 8: User Story 6 - 保持一致且安全的基础体验 (Priority: P2)

**Goal**: Deliver consistent global context switching, search, loading feedback, and operation status UX across the platform.

**Independent Test**: Switch cluster/namespace from the top bar and verify current views refresh automatically while all operations show loading, success, and error feedback.

- [X] T061 [P] [US6] Implement top-level cluster and namespace switcher components bound to the global store in `frontend/src/components/layout/GlobalContextSwitcher.tsx`
- [X] T062 [P] [US6] Implement shared resource search state and reusable search toolbar in `frontend/src/components/tables/ResourceSearchBar.tsx`
- [X] T063 [P] [US6] Implement shared async loading overlays, optimistic button locks, and toast feedback patterns in `frontend/src/components/feedback/AsyncFeedback.tsx`
- [X] T064 [P] [US6] Implement backend operation recording and frontend operation feedback rendering in `backend/internal/service/platform/operations.go` and `frontend/src/features/platform/components/OperationToastHost.tsx`
- [X] T065 [US6] Apply global context refresh, search, and feedback patterns across all resource pages in `frontend/src/features/` and `frontend/src/hooks/useContextRefresh.ts`

**Checkpoint**: The full product has a coherent and safe operator experience across every module.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Finalize packaging, compatibility, documentation, and end-to-end validation.

- [X] T066 [P] Add frontend asset embedding and production static file serving in `backend/cmd/server/main.go` and `backend/static/`
- [X] T067 [P] Add Kubernetes 1.28-1.36 compatibility matrix helpers and fallback logic in `backend/internal/kubernetes/versioning/matrix.go`
- [X] T068 [P] Add structured audit-safe logging for cluster operations and API failures in `backend/internal/api/middleware/logging.go` and `backend/internal/service/`
- [X] T069 [P] Validate and refine the OpenAPI contract against implemented handlers in `specs/001-multicluster-mvp/contracts/openapi.yaml`
- [X] T070 [P] Add standalone Docker Compose deployment file and env template in `docker-compose.yml` and `.env.compose.example`
- [X] T071 [P] Update developer and deployment documentation in `specs/001-multicluster-mvp/quickstart.md` and `README.md`
- [X] T072 Run manual MVP quickstart and Docker Compose deployment validation and record any fixes in `specs/001-multicluster-mvp/quickstart.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1: Setup** has no dependencies and starts immediately.
- **Phase 2: Foundational** depends on Phase 1 and blocks all user stories.
- **Phases 3-5 (US1-US3)** depend on Phase 2. They are ordered by MVP value, with US1 first, then US2, then US3.
- **Phases 6-8 (US4-US6)** depend on Phase 2 and can start after the P1 chain is stable.
- **Phase 9: Polish** depends on all desired user stories being complete.

### User Story Dependencies

- **US1**: Starts after foundational work and has no dependency on other stories.
- **US2**: Starts after foundational work and benefits from the global cluster context built for US1, but remains independently testable.
- **US3**: Starts after foundational work and assumes cluster/namespace context handling is available.
- **US4**: Starts after foundational work and can proceed once shared resource handlers and page patterns from earlier stories are available.
- **US5**: Starts after foundational work and reuses cluster resolution plus API feedback patterns.
- **US6**: Starts after foundational work and should be integrated across all implemented pages before polish.

### Within Each User Story

- Backend services before API handlers.
- API handlers before frontend service clients.
- Frontend service clients before pages and modal flows.
- Confirmation and feedback UX before story sign-off.

### Parallel Opportunities

- Setup tasks `T002-T006` can largely run in parallel.
- Foundational tasks `T008-T018` can be split between backend and frontend tracks after `T007`.
- Within each story, backend services and frontend pages marked `[P]` can proceed in parallel once route and contract direction is agreed.
- `T066-T070` in polish can run in parallel before final manual validation.

---

## Parallel Example: User Story 1

```bash
Task: "T020 [US1] Implement cluster credential payload parsing in backend/internal/cluster/credentials/parser.go"
Task: "T024 [US1] Implement cluster list, create, edit, and detail API clients in frontend/src/services/cluster-service.ts"
Task: "T025 [US1] Implement cluster onboarding form in frontend/src/features/clusters/components/ClusterOnboardForm.tsx"
```

## Parallel Example: User Story 3

```bash
Task: "T037 [US3] Implement workload query services in backend/internal/service/workloads/query_service.go"
Task: "T041 [US3] Implement workload and Pod API clients in frontend/src/services/workload-service.ts and frontend/src/services/pod-service.ts"
Task: "T042 [US3] Implement unified workload list page in frontend/src/features/workloads/pages/WorkloadListPage.tsx"
```

## Parallel Example: User Story 5

```bash
Task: "T054 [US5] Implement YAML parse, validate, apply, and export services in backend/internal/kubernetes/yamlapply/"
Task: "T057 [US5] Integrate Monaco editor in frontend/src/components/yaml/MonacoYamlEditor.tsx"
Task: "T058 [US5] Implement YAML center page in frontend/src/features/yaml-center/pages/YamlCenterPage.tsx"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: User Story 1
4. Stop and validate cluster onboarding, list, overview, disable, recheck, and delete flows

### Incremental Delivery

1. Setup + Foundational establish the reusable backend proxy and frontend shell
2. Add US1 for cluster onboarding and context
3. Add US2 for namespace CRUD and risk-aware deletion
4. Add US3 for core workload management
5. Add US4 and US5 for supporting resources and native YAML workflows
6. Add US6 to unify context switching and feedback patterns across the app
7. Finish with compatibility, packaging, and quickstart validation

### Suggested MVP Scope

The smallest valuable MVP slice is **US1 only**. The smallest operationally useful
kubectl-replacement slice is **US1 + US2 + US3**.

---

## Notes

- All tasks follow the required checklist format.
- File paths are concrete and aligned with the implementation plan.
- No tasks introduce constitution-forbidden domains such as monitoring, logging aggregation,
  fine-grained RBAC, cluster lifecycle management, bulk operations, or force delete.
