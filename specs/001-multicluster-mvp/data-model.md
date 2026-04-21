# Data Model: K8s ManyClusterManager MVP

## Domain Entities

### Cluster

Represents one onboarded Kubernetes cluster.

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| id | UUID string | Yes | Primary public identifier |
| sourceType | enum(`kubeconfig`,`token`) | Yes | Onboarding path |
| apiServer | string | Yes | Canonical API server URL |
| displayName | string | Yes | User-defined alias, unique within platform |
| remark | string | No | Free-form operator note |
| enabled | boolean | Yes | Disabled clusters are hidden from default active views |
| status | enum(`online`,`offline`,`unknown`) | Yes | Derived from last health check |
| k8sVersion | string | No | Last discovered server version |
| nodeCount | integer | No | Last known summary |
| namespaceCount | integer | No | Last known summary |
| lastCheckedAt | timestamp | No | Last connectivity check |
| lastError | string | No | Last failure reason |
| createdAt | timestamp | Yes | Audit field |
| updatedAt | timestamp | Yes | Audit field |
| deletedAt | timestamp | No | Soft-delete timestamp for platform record |

### ClusterCredential

Stores encrypted access material for a cluster.

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| clusterId | UUID string | Yes | One-to-one with cluster |
| credentialType | enum(`kubeconfig`,`token`) | Yes | Determines payload shape |
| encryptedPayload | bytes/base64 | Yes | AES-256-GCM ciphertext |
| nonce | bytes/base64 | Yes | Per-record random nonce |
| keyVersion | string | Yes | Encryption-key version |
| payloadChecksum | string | Yes | Integrity/debug helper |
| createdAt | timestamp | Yes | Audit field |
| updatedAt | timestamp | Yes | Audit field |

### ClusterLabel

Represents a user-defined label for cluster grouping and filtering.

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| id | integer | Yes | Primary key |
| clusterId | UUID string | Yes | Foreign key to cluster |
| labelKey | string | Yes | Label key |
| labelValue | string | Yes | Label value |
| createdAt | timestamp | Yes | Audit field |

### ClusterStatusSnapshot

Represents the last known non-sensitive cluster summary retained for offline
display.

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| clusterId | UUID string | Yes | Foreign key to cluster |
| connectivityStatus | enum(`online`,`offline`,`unknown`) | Yes | Last observed health |
| k8sVersion | string | No | Last discovered version |
| nodeCount | integer | No | Last known node count |
| namespaceCount | integer | No | Last known namespace count |
| resourceSummaryJson | JSON text | No | Counts for Pods, Deployments, StatefulSets, DaemonSets, Jobs, CronJobs, Services, ConfigMaps, Secrets, PVCs |
| permissionSummaryJson | JSON text | No | Supported MVP action matrix |
| checkedAt | timestamp | Yes | Snapshot time |
| errorMessage | string | No | Last health-check failure |

### OperationRecord

Represents a user-visible state-changing or streamed operation result.

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| id | UUID string | Yes | Primary key |
| clusterId | UUID string | Yes | Target cluster |
| namespace | string | No | Target namespace when applicable |
| resourceKind | string | No | Target resource type |
| resourceName | string | No | Target resource name |
| action | enum(`create`,`update`,`delete`,`scale`,`restart`,`rollback`,`applyYaml`,`recheck`,`disable`,`enable`) | Yes | Operation type |
| status | enum(`pending`,`success`,`failed`,`cancelled`) | Yes | Final state |
| requestSummaryJson | JSON text | No | Safe, non-secret request summary |
| errorMessage | string | No | User-visible failure reason |
| startedAt | timestamp | Yes | Audit field |
| finishedAt | timestamp | No | Completion time |

### UiPreference

Represents non-sensitive platform-level UI preferences.

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| preferenceKey | string | Yes | Primary key |
| preferenceValue | string | Yes | Serialized value |
| updatedAt | timestamp | Yes | Audit field |

## Relationships

- `Cluster` 1:1 `ClusterCredential`
- `Cluster` 1:N `ClusterLabel`
- `Cluster` 1:N `ClusterStatusSnapshot`
- `Cluster` 1:N `OperationRecord`

## Lifecycle Rules

- A `Cluster` starts as `unknown`, becomes `online` only after successful health
  and permission checks, and becomes `offline` after failed recheck or failed
  lazy reconnect.
- Disabling a cluster changes `enabled=false` without touching credentials or
  snapshots.
- Deleting a cluster soft-deletes the platform record and removes it from active
  views but never sends destructive calls to the real cluster.
- `OperationRecord` is append-only after completion except for finalizing
  `status`, `errorMessage`, and `finishedAt`.

## Validation Rules

- `displayName` must be unique among non-deleted clusters.
- `apiServer` must be a valid HTTPS URL unless local development explicitly uses
  a trusted non-HTTPS endpoint.
- `labelKey` + `labelValue` pairs must be unique per cluster.
- `encryptedPayload`, `nonce`, and `keyVersion` must always be present together.
- `resourceSummaryJson` must exclude raw Kubernetes manifests and keep only
  non-sensitive counters and summaries.

## SQLite Schema

### `clusters`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID |
| source_type | TEXT | NOT NULL CHECK (`source_type` IN ('kubeconfig','token')) | Credential source |
| api_server | TEXT | NOT NULL | Canonical API server URL |
| display_name | TEXT | NOT NULL UNIQUE | Cluster alias |
| remark | TEXT | NULL | Operator note |
| enabled | INTEGER | NOT NULL DEFAULT 1 CHECK (`enabled` IN (0,1)) | Enabled flag |
| status | TEXT | NOT NULL DEFAULT 'unknown' CHECK (`status` IN ('online','offline','unknown')) | Last known status |
| k8s_version | TEXT | NULL | Last known version |
| node_count | INTEGER | NULL | Last known node count |
| namespace_count | INTEGER | NULL | Last known namespace count |
| last_checked_at | DATETIME | NULL | Last connectivity check |
| last_error | TEXT | NULL | Last error summary |
| created_at | DATETIME | NOT NULL | Created time |
| updated_at | DATETIME | NOT NULL | Updated time |
| deleted_at | DATETIME | NULL | Soft-delete time |

### `cluster_credentials`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| cluster_id | TEXT | PRIMARY KEY REFERENCES `clusters`(`id`) ON DELETE CASCADE | Cluster foreign key |
| credential_type | TEXT | NOT NULL CHECK (`credential_type` IN ('kubeconfig','token')) | Payload type |
| encrypted_payload | BLOB | NOT NULL | AES-256-GCM ciphertext |
| nonce | BLOB | NOT NULL | Unique nonce |
| key_version | TEXT | NOT NULL | Encryption key version |
| payload_checksum | TEXT | NOT NULL | Payload checksum |
| created_at | DATETIME | NOT NULL | Created time |
| updated_at | DATETIME | NOT NULL | Updated time |

### `cluster_labels`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | INTEGER | PRIMARY KEY AUTOINCREMENT | Row id |
| cluster_id | TEXT | NOT NULL REFERENCES `clusters`(`id`) ON DELETE CASCADE | Cluster foreign key |
| label_key | TEXT | NOT NULL | Label key |
| label_value | TEXT | NOT NULL | Label value |
| created_at | DATETIME | NOT NULL | Created time |

Unique constraint: (`cluster_id`, `label_key`, `label_value`)

### `cluster_status_snapshots`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | INTEGER | PRIMARY KEY AUTOINCREMENT | Row id |
| cluster_id | TEXT | NOT NULL REFERENCES `clusters`(`id`) ON DELETE CASCADE | Cluster foreign key |
| connectivity_status | TEXT | NOT NULL CHECK (`connectivity_status` IN ('online','offline','unknown')) | Status |
| k8s_version | TEXT | NULL | Server version |
| node_count | INTEGER | NULL | Node count |
| namespace_count | INTEGER | NULL | Namespace count |
| resource_summary_json | TEXT | NULL | JSON summary |
| permission_summary_json | TEXT | NULL | JSON capability matrix |
| checked_at | DATETIME | NOT NULL | Snapshot timestamp |
| error_message | TEXT | NULL | Failure reason |

Index: (`cluster_id`, `checked_at` DESC)

### `operation_records`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | TEXT | PRIMARY KEY | UUID |
| cluster_id | TEXT | NOT NULL REFERENCES `clusters`(`id`) ON DELETE CASCADE | Target cluster |
| namespace | TEXT | NULL | Target namespace |
| resource_kind | TEXT | NULL | Target kind |
| resource_name | TEXT | NULL | Target name |
| action | TEXT | NOT NULL | Operation type |
| status | TEXT | NOT NULL CHECK (`status` IN ('pending','success','failed','cancelled')) | Operation status |
| request_summary_json | TEXT | NULL | Safe summary payload |
| error_message | TEXT | NULL | Failure message |
| started_at | DATETIME | NOT NULL | Start time |
| finished_at | DATETIME | NULL | End time |

Index: (`cluster_id`, `started_at` DESC)

### `ui_preferences`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| preference_key | TEXT | PRIMARY KEY | Preference name |
| preference_value | TEXT | NOT NULL | Serialized value |
| updated_at | DATETIME | NOT NULL | Updated time |
