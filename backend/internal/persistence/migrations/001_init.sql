CREATE TABLE IF NOT EXISTS clusters (
    id TEXT PRIMARY KEY,
    source_type TEXT NOT NULL CHECK (source_type IN ('kubeconfig','token')),
    api_server TEXT NOT NULL,
    display_name TEXT NOT NULL UNIQUE,
    remark TEXT NULL,
    enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0,1)),
    status TEXT NOT NULL DEFAULT 'unknown' CHECK (status IN ('online','offline','unknown')),
    k8s_version TEXT NULL,
    node_count INTEGER NULL,
    namespace_count INTEGER NULL,
    last_checked_at DATETIME NULL,
    last_error TEXT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    deleted_at DATETIME NULL
);

CREATE TABLE IF NOT EXISTS cluster_credentials (
    cluster_id TEXT PRIMARY KEY REFERENCES clusters(id) ON DELETE CASCADE,
    credential_type TEXT NOT NULL CHECK (credential_type IN ('kubeconfig','token')),
    encrypted_payload BLOB NOT NULL,
    nonce BLOB NOT NULL,
    key_version TEXT NOT NULL,
    payload_checksum TEXT NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS cluster_labels (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    cluster_id TEXT NOT NULL REFERENCES clusters(id) ON DELETE CASCADE,
    label_key TEXT NOT NULL,
    label_value TEXT NOT NULL,
    created_at DATETIME NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_cluster_labels_unique
ON cluster_labels(cluster_id, label_key, label_value);

CREATE TABLE IF NOT EXISTS cluster_status_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    cluster_id TEXT NOT NULL REFERENCES clusters(id) ON DELETE CASCADE,
    connectivity_status TEXT NOT NULL CHECK (connectivity_status IN ('online','offline','unknown')),
    k8s_version TEXT NULL,
    node_count INTEGER NULL,
    namespace_count INTEGER NULL,
    resource_summary_json TEXT NULL,
    permission_summary_json TEXT NULL,
    checked_at DATETIME NOT NULL,
    error_message TEXT NULL
);

CREATE INDEX IF NOT EXISTS idx_cluster_status_snapshots_recent
ON cluster_status_snapshots(cluster_id, checked_at DESC);

CREATE TABLE IF NOT EXISTS operation_records (
    id TEXT PRIMARY KEY,
    cluster_id TEXT NOT NULL REFERENCES clusters(id) ON DELETE CASCADE,
    namespace TEXT NULL,
    resource_kind TEXT NULL,
    resource_name TEXT NULL,
    action TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending','success','failed','cancelled')),
    request_summary_json TEXT NULL,
    error_message TEXT NULL,
    started_at DATETIME NOT NULL,
    finished_at DATETIME NULL
);

CREATE INDEX IF NOT EXISTS idx_operation_records_recent
ON operation_records(cluster_id, started_at DESC);

CREATE TABLE IF NOT EXISTS ui_preferences (
    preference_key TEXT PRIMARY KEY,
    preference_value TEXT NOT NULL,
    updated_at DATETIME NOT NULL
);
