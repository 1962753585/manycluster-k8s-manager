package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func OpenSQLite(ctx context.Context, path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create sqlite directory: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode=WAL;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable WAL: %w", err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys=ON;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	return db, nil
}

func Migrate(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS clusters (
    id TEXT PRIMARY KEY,
    source_type TEXT NOT NULL CHECK (source_type IN ('kubeconfig','token')),
    api_server TEXT NOT NULL,
    display_name TEXT NOT NULL UNIQUE,
    remark TEXT,
    enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0,1)),
    status TEXT NOT NULL DEFAULT 'unknown' CHECK (status IN ('online','offline','unknown')),
    k8s_version TEXT,
    node_count INTEGER,
    namespace_count INTEGER,
    last_checked_at DATETIME,
    last_error TEXT,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    deleted_at DATETIME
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
    created_at DATETIME NOT NULL,
    UNIQUE (cluster_id, label_key, label_value)
);
CREATE TABLE IF NOT EXISTS cluster_status_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    cluster_id TEXT NOT NULL REFERENCES clusters(id) ON DELETE CASCADE,
    connectivity_status TEXT NOT NULL CHECK (connectivity_status IN ('online','offline','unknown')),
    k8s_version TEXT,
    node_count INTEGER,
    namespace_count INTEGER,
    resource_summary_json TEXT,
    permission_summary_json TEXT,
    checked_at DATETIME NOT NULL,
    error_message TEXT
);
CREATE INDEX IF NOT EXISTS idx_cluster_status_snapshots_cluster_checked
    ON cluster_status_snapshots(cluster_id, checked_at DESC);
CREATE TABLE IF NOT EXISTS operation_records (
    id TEXT PRIMARY KEY,
    cluster_id TEXT NOT NULL REFERENCES clusters(id) ON DELETE CASCADE,
    namespace TEXT,
    resource_kind TEXT,
    resource_name TEXT,
    action TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending','success','failed','cancelled')),
    request_summary_json TEXT,
    error_message TEXT,
    started_at DATETIME NOT NULL,
    finished_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_operation_records_cluster_started
    ON operation_records(cluster_id, started_at DESC);
CREATE TABLE IF NOT EXISTS ui_preferences (
    preference_key TEXT PRIMARY KEY,
    preference_value TEXT NOT NULL,
    updated_at DATETIME NOT NULL
);`

	_, err := db.ExecContext(ctx, schema)
	if err != nil {
		return fmt.Errorf("migrate sqlite schema: %w", err)
	}
	return nil
}
