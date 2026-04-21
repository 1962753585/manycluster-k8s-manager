<!--
Sync Impact Report
- Version change: N/A -> 1.0.0
- Modified principles:
  - Placeholder Principle 1 -> I. Kubectl-Parity MVP
  - Placeholder Principle 2 -> II. Explicit Scope Red Lines
  - Placeholder Principle 3 -> III. Native Kubernetes API Fidelity
  - Placeholder Principle 4 -> IV. Security and Safe Operations
  - Placeholder Principle 5 -> V. Minimal Stack and Cross-Version Consistency
- Added sections:
  - Technical Guardrails
  - Development Workflow and Delivery Gates
- Removed sections:
  - None
- Templates requiring updates:
  - ⚠ pending /Users/lixin/Desktop/ai_project/k8s-manyclustermanager/.specify/templates/plan-template.md
  - ⚠ pending /Users/lixin/Desktop/ai_project/k8s-manyclustermanager/.specify/templates/spec-template.md
  - ⚠ pending /Users/lixin/Desktop/ai_project/k8s-manyclustermanager/.specify/templates/tasks-template.md
  - ⚠ pending .specify/templates/commands/*.md (directory not present, nothing to sync)
- Follow-up TODOs:
  - None
-->
# K8s ManyClusterManager MVP Constitution

## Core Principles

### I. Kubectl-Parity MVP
The product MUST do one job only: provide a lightweight multi-cluster Kubernetes
web interface that replaces the most common `kubectl` resource operations for
operators and developers. Every feature MUST map directly to an everyday
resource-management action such as cluster selection, namespace switching,
resource listing, detail inspection, create, edit, restart, scale, or standard
delete. Any work that does not strengthen this kubectl-parity workflow is out of
scope for MVP.

Rationale: the project succeeds only if it becomes a clearer interface for the
operations people already perform with `kubectl`, not a general platform.

### II. Explicit Scope Red Lines
The following capabilities are prohibited in MVP and MUST NOT appear in specs,
plans, tasks, code, or release notes unless this constitution is amended first:
CI/CD, pipelines, image management, metrics monitoring, log aggregation,
alerting systems, fine-grained RBAC, user roles, organization management,
cluster creation, cluster upgrade, cluster destruction, Ingress management, PV
management, deep Node management, bulk operations, and force delete. The system
MUST support only management of already existing clusters that have been brought
under management.

Rationale: strict exclusions are required to keep the MVP narrow enough to ship
and to avoid drifting into adjacent platform products.

### III. Native Kubernetes API Fidelity
All backend behavior MUST be implemented in Go 1.22+ and interact with
Kubernetes through official `k8s.io/client-go` clients. All frontend work MUST
use React 18 and TypeScript. Frontend-backend communication MUST use a unified
RESTful API style. Every user action that changes or reads cluster state MUST
map transparently to a standard Kubernetes API operation; hidden orchestration,
black-box abstractions, and workflow engines are forbidden.

Rationale: native API fidelity keeps operator expectations aligned with actual
cluster behavior and reduces debugging ambiguity.

### IV. Security and Safe Operations
Cluster credentials, kubeconfigs, tokens, and equivalent secrets MUST be
encrypted at rest and MUST never be hard-coded, committed in plaintext, or
returned to the UI unnecessarily. Any state-changing action MUST require an
explicit user confirmation that identifies the exact cluster, namespace,
resource kind, and resource name being affected. MVP safety constraints are
non-negotiable: no bulk mutations, no force deletion, and no ambiguous
destructive actions. UI and API responses MUST clearly report success, failure,
and whether cluster state may have partially changed.

Rationale: a multi-cluster control surface must default to caution because a
small mistake can affect production resources immediately.

### V. Minimal Stack and Cross-Version Consistency
The architecture MUST stay minimal and rely on stable, mainstream dependencies.
New dependencies MUST be introduced only when they provide clear MVP value and
when a simpler option is insufficient. The product MUST behave consistently
across Kubernetes 1.28 through 1.36. If a version-specific difference cannot be
avoided, the behavior difference MUST be documented, tested, and made visible to
the user rather than hidden.

Rationale: minimal dependencies and strict compatibility are essential for a
tool that must operate reliably across heterogeneous clusters.

## Technical Guardrails

- Backend language is fixed to Go 1.22 or newer.
- Frontend language is fixed to React 18 plus TypeScript.
- Kubernetes access MUST use official `k8s.io/client-go`.
- Frontend-backend communication MUST use a unified RESTful API convention.
- Compatibility target is Kubernetes 1.28 through 1.36 inclusive.
- Frontend and backend MUST remain separated by clear API contracts.
- Go code MUST follow official Go style and be formatted with `gofmt`.
- TypeScript code MUST pass ESLint and Prettier formatting.
- Sensitive values such as cluster credentials and tokens MUST never be
  hard-coded in source, configuration templates, examples, or tests.

## Development Workflow and Delivery Gates

- Git Flow is mandatory.
  `main` MUST remain stable and receive only tested `release/*` and
  `hotfix/*` merges.
  `develop` MUST be the integration branch for ongoing development.
  `feature/*` branches MUST be created from `develop` and merged back into
  `develop`.
  `release/*` branches MUST be created from `develop` and merged into both
  `main` and `develop`.
  `hotfix/*` branches MUST be created from `main` and merged into both `main`
  and `develop`.
- Commit messages MUST follow Conventional Commits.
- Every completed feature increment MUST be committed to Git immediately after
  development is finished; leaving finished feature work uncommitted is not
  allowed.
- All merges to `main` and `develop` MUST pass code review.
- Project versioning MUST follow Semantic Versioning 2.0.0.
- Plans, specs, and review notes MUST explicitly confirm that MVP red lines are
  preserved, Kubernetes 1.28-1.36 compatibility is considered, and state-changing
  actions include user confirmation.
- User experience requirements are mandatory: global cluster switching, global
  namespace switching, timely operation feedback, and clear loading states MUST
  exist for all remote cluster interactions.

## Governance

This constitution supersedes conflicting guidance in specifications, plans,
tasks, and implementation notes. Every feature review, code review, and release
review MUST verify compliance with the five core principles and the technical
guardrails above. Any exception requires an explicit constitution amendment with
documented rationale before implementation starts.

Constitution versioning follows Semantic Versioning:

- MAJOR: removes or weakens a principle, red line, or governance rule
- MINOR: adds a new principle, section, or materially stronger mandatory rule
- PATCH: clarifies wording without changing governance intent

Amendments require approval through repository review and MUST trigger a sync
review of dependent templates and process docs. Compliance reviews MUST reject
work that introduces forbidden platform domains, violates the mandated stack,
weakens safety controls, skips post-feature Git commits, or leaves Kubernetes
1.28-1.36 compatibility unverified.

**Version**: 1.0.0 | **Ratified**: 2026-04-21 | **Last Amended**: 2026-04-21
