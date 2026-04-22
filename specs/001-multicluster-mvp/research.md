# Research: K8s ManyClusterManager MVP

## Decision 1: Cluster credential storage

- **Decision**: Store cluster credentials in SQLite as AES-256-GCM encrypted
  blobs with per-record nonce, key version, checksum, and metadata separated
  from the encrypted payload.
- **Rationale**: This satisfies the constitution requirement for encrypted
  credential storage, keeps the MVP operationally simple, and allows future
  migration to another database without changing the encryption envelope.
- **Alternatives considered**:
  - Store credentials in plaintext kubeconfig format: rejected for security.
  - Store credentials in an external secret manager from day one: rejected for
    MVP complexity and deployment overhead.

## Decision 2: Cluster connectivity and permission checks

- **Decision**: On cluster onboarding and recheck, perform a two-step validation:
  connectivity via the Kubernetes discovery client and capability checks via a
  minimum required operation matrix covering read access for cluster overview and
  write access only for explicitly supported MVP actions.
- **Rationale**: Discovery confirms the API server is reachable and identifies
  version information, while the capability matrix gives users concrete error
  feedback without building a platform-wide RBAC system.
- **Alternatives considered**:
  - Ping only the API server: rejected because it does not prove usable access.
  - Full self-subject rules review for every resource: rejected as broader than
    MVP and likely noisy across clusters.

## Decision 3: Multi-cluster Kubernetes API proxy pattern

- **Decision**: Keep an in-memory client registry keyed by cluster ID. Each
  request resolves a cluster context, decrypts credentials on demand, creates or
  reuses a typed/dynamic client bundle, and routes through resource-specific
  service handlers.
- **Rationale**: This centralizes connection management, keeps handlers thin, and
  isolates cluster-specific failures without persisting Kubernetes resource data.
- **Alternatives considered**:
  - Persist long-lived clients only: rejected because credential rotation and
    offline transitions become harder to refresh cleanly.
  - Generic pass-through proxy for all Kubernetes paths: rejected because the UI
    still needs stable resource-specific response shapes and safety checks.

## Decision 4: Permission error handling

- **Decision**: Normalize Kubernetes authorization and not-found errors into a
  stable API error envelope with `code`, `message`, `details`, `clusterId`, and
  `namespace` fields.
- **Rationale**: Operators need actionable failures, and the frontend should not
  parse raw Kubernetes error strings in many places.
- **Alternatives considered**:
  - Return raw upstream error bodies unchanged: rejected for UX inconsistency.

## Decision 5: Real-time Pod logs transport

- **Decision**: Expose Pod log streaming through a REST-compatible Server-Sent
  Events endpoint backed by `client-go` log stream readers. Support line-based
  streaming, cancellation on disconnect, and optional tail/follow parameters.
- **Rationale**: SSE fits the REST API requirement better than WebSocket for this
  one-way stream and is simple to consume in the browser.
- **Alternatives considered**:
  - Poll log chunks repeatedly: rejected for latency and UX.
  - WebSocket-only logs: rejected because it adds a second transport model to MVP.

## Decision 6: YAML validation and apply flow

- **Decision**: YAML apply uses a staged pipeline: parse multi-document YAML,
  validate syntax, decode into unstructured objects, resolve target
  cluster/namespace, perform server-side dry-run validation when supported, then
  execute apply/create/update using dynamic clients.
- **Rationale**: This distinguishes syntax problems from Kubernetes validation
  failures and keeps behavior close to native Kubernetes semantics.
- **Alternatives considered**:
  - Client-side syntax validation only: rejected because schema and admission
    failures would remain opaque.
  - Shelling out to `kubectl apply`: rejected because the constitution requires
    native Kubernetes API fidelity through `client-go`.

## Decision 7: Global cluster and namespace state

- **Decision**: Use a single Zustand store for active cluster, active namespace,
  search terms, and operation feedback. Persist only safe UI preferences locally
  in the browser and refetch server data when context changes.
- **Rationale**: This keeps cross-page context consistent while avoiding local
  caching of sensitive Kubernetes resource state.
- **Alternatives considered**:
  - URL-only context state: rejected because global switching and modal flows are
    less ergonomic.
  - Full server-side session storage: rejected for MVP complexity.

## Decision 8: Kubernetes version compatibility strategy

- **Decision**: Use typed clients for stable core resources and dynamic clients
  for version-sensitive operations such as generic YAML apply/export. Maintain a
  compatibility matrix in code that maps each MVP resource to preferred API
  versions and fallback behavior across Kubernetes 1.28-1.36.
- **Rationale**: This minimizes custom version branching while keeping behavior
  consistent on supported clusters.
- **Alternatives considered**:
  - Rely only on typed clients everywhere: rejected because generic YAML and
    mixed-resource handling become awkward.
  - Use only dynamic clients everywhere: rejected because typed access improves
    readability and safety for core resource workflows.

## Decision 9: Single-binary deployment

- **Decision**: Build the frontend with Vite, embed the generated static assets
  into the Go binary for production, and also ship a Docker image with the same
  binary and a writable volume for SQLite and encryption-key material.
- **Rationale**: This preserves the simple deployment target requested by the
  user while keeping local frontend/backend development separate.
- **Alternatives considered**:
  - Separate frontend and backend deployment in MVP: rejected because the user
    explicitly prefers a single-binary delivery model.

## Decision 11: Docker Compose standalone deployment

- **Decision**: Provide a `docker-compose.yml` that runs the single backend
  binary container, mounts a persistent data volume for SQLite, injects
  encryption configuration through environment variables or env files, and
  exposes one HTTP entrypoint.
- **Rationale**: This gives users a reproducible standalone deployment path
  without changing the MVP architecture or introducing extra runtime services.
- **Alternatives considered**:
  - Support only raw `docker run`: rejected because it is less repeatable and
    harder to document for operators.
  - Add separate containers for frontend and backend in MVP: rejected because it
    complicates deployment without adding user value.

## Decision 10: Database usage boundary

- **Decision**: Persist only platform-owned data: cluster definitions, encrypted
  credentials, last known cluster summary, operation records, and global
  preferences. Never persist full Kubernetes resource manifests or logs.
- **Rationale**: This matches the architecture constraint and prevents local data
  from drifting away from live cluster truth.
- **Alternatives considered**:
  - Local resource cache for all Kubernetes lists: rejected because it increases
    sync complexity and violates the “do not store Kubernetes resource data”
    boundary.
