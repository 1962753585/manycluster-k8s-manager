package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/models"
)

var ErrNotFound = errors.New("not found")

type ClusterRepository struct {
	db *sql.DB
}

func NewClusterRepository(db *sql.DB) *ClusterRepository {
	return &ClusterRepository{db: db}
}

func (r *ClusterRepository) Create(ctx context.Context, cluster models.Cluster, credential models.Credential) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO clusters (
			id, source_type, api_server, display_name, remark, enabled, status,
			k8s_version, node_count, namespace_count, last_checked_at, last_error,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		cluster.ID, cluster.SourceType, cluster.APIServer, cluster.DisplayName, cluster.Remark,
		boolInt(cluster.Enabled), cluster.Status, cluster.K8sVersion, cluster.NodeCount,
		cluster.NamespaceCount, cluster.LastCheckedAt, cluster.LastError, cluster.CreatedAt, cluster.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert cluster: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO cluster_credentials (
			cluster_id, credential_type, encrypted_payload, nonce, key_version,
			payload_checksum, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		credential.ClusterID, credential.CredentialType, credential.EncryptedPayload, credential.Nonce,
		credential.KeyVersion, credential.PayloadChecksum, credential.CreatedAt, credential.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert cluster credential: %w", err)
	}

	for _, label := range cluster.Labels {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO cluster_labels (cluster_id, label_key, label_value, created_at) VALUES (?, ?, ?, ?)`,
			cluster.ID, label.Key, label.Value, cluster.CreatedAt,
		); err != nil {
			return fmt.Errorf("insert cluster label: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit cluster transaction: %w", err)
	}
	return nil
}

func (r *ClusterRepository) List(ctx context.Context) ([]models.Cluster, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, source_type, api_server, display_name, remark, enabled, status,
		       k8s_version, node_count, namespace_count, last_checked_at, last_error,
		       created_at, updated_at, deleted_at
		FROM clusters
		WHERE deleted_at IS NULL
		ORDER BY created_at ASC`)
	if err != nil {
		return nil, fmt.Errorf("list clusters: %w", err)
	}
	defer rows.Close()

	var clusters []models.Cluster
	for rows.Next() {
		cluster, err := scanCluster(rows)
		if err != nil {
			return nil, err
		}
		cluster.Labels, err = r.labelsForCluster(ctx, cluster.ID)
		if err != nil {
			return nil, err
		}
		clusters = append(clusters, cluster)
	}
	return clusters, nil
}

func (r *ClusterRepository) Get(ctx context.Context, id string) (models.Cluster, models.Credential, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, source_type, api_server, display_name, remark, enabled, status,
		       k8s_version, node_count, namespace_count, last_checked_at, last_error,
		       created_at, updated_at, deleted_at
		FROM clusters
		WHERE id = ? AND deleted_at IS NULL`, id)
	cluster, err := scanCluster(row)
	if err != nil {
		return models.Cluster{}, models.Credential{}, err
	}
	cluster.Labels, err = r.labelsForCluster(ctx, cluster.ID)
	if err != nil {
		return models.Cluster{}, models.Credential{}, err
	}

	var credential models.Credential
	err = r.db.QueryRowContext(ctx, `
		SELECT cluster_id, credential_type, encrypted_payload, nonce, key_version, payload_checksum, created_at, updated_at
		FROM cluster_credentials WHERE cluster_id = ?`, id,
	).Scan(
		&credential.ClusterID, &credential.CredentialType, &credential.EncryptedPayload, &credential.Nonce,
		&credential.KeyVersion, &credential.PayloadChecksum, &credential.CreatedAt, &credential.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Cluster{}, models.Credential{}, ErrNotFound
	}
	if err != nil {
		return models.Cluster{}, models.Credential{}, fmt.Errorf("load cluster credential: %w", err)
	}
	return cluster, credential, nil
}

func (r *ClusterRepository) UpdateMetadata(ctx context.Context, cluster models.Cluster) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		UPDATE clusters
		SET display_name = ?, remark = ?, enabled = ?, status = ?, k8s_version = ?,
		    node_count = ?, namespace_count = ?, last_checked_at = ?, last_error = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		cluster.DisplayName, cluster.Remark, boolInt(cluster.Enabled), cluster.Status, cluster.K8sVersion,
		cluster.NodeCount, cluster.NamespaceCount, cluster.LastCheckedAt, cluster.LastError, cluster.UpdatedAt, cluster.ID,
	)
	if err != nil {
		return fmt.Errorf("update cluster metadata: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("read rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM cluster_labels WHERE cluster_id = ?`, cluster.ID); err != nil {
		return fmt.Errorf("delete old labels: %w", err)
	}
	for _, label := range cluster.Labels {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO cluster_labels (cluster_id, label_key, label_value, created_at) VALUES (?, ?, ?, ?)`,
			cluster.ID, label.Key, label.Value, cluster.UpdatedAt,
		); err != nil {
			return fmt.Errorf("insert cluster label: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update tx: %w", err)
	}
	return nil
}

func (r *ClusterRepository) SoftDelete(ctx context.Context, id string, deletedAt time.Time) error {
	res, err := r.db.ExecContext(ctx, `UPDATE clusters SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`, deletedAt, deletedAt, id)
	if err != nil {
		return fmt.Errorf("soft delete cluster: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("read delete rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ClusterRepository) StoreSnapshot(ctx context.Context, clusterID string, summary any, permissions map[string]bool, cluster models.Cluster, checkedAt time.Time) error {
	summaryJSON, err := json.Marshal(summary)
	if err != nil {
		return fmt.Errorf("marshal resource summary: %w", err)
	}
	permJSON, err := json.Marshal(permissions)
	if err != nil {
		return fmt.Errorf("marshal permission summary: %w", err)
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO cluster_status_snapshots (
		    cluster_id, connectivity_status, k8s_version, node_count, namespace_count,
		    resource_summary_json, permission_summary_json, checked_at, error_message
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		clusterID, cluster.Status, cluster.K8sVersion, cluster.NodeCount, cluster.NamespaceCount, string(summaryJSON), string(permJSON), checkedAt, cluster.LastError,
	)
	if err != nil {
		return fmt.Errorf("insert cluster snapshot: %w", err)
	}
	return nil
}

func (r *ClusterRepository) labelsForCluster(ctx context.Context, clusterID string) ([]models.Label, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT label_key, label_value FROM cluster_labels WHERE cluster_id = ? ORDER BY id ASC`, clusterID)
	if err != nil {
		return nil, fmt.Errorf("list cluster labels: %w", err)
	}
	defer rows.Close()

	var labels []models.Label
	for rows.Next() {
		var label models.Label
		if err := rows.Scan(&label.Key, &label.Value); err != nil {
			return nil, fmt.Errorf("scan cluster label: %w", err)
		}
		labels = append(labels, label)
	}
	return labels, nil
}

func scanCluster(scanner interface{ Scan(...any) error }) (models.Cluster, error) {
	var cluster models.Cluster
	var enabled int
	err := scanner.Scan(
		&cluster.ID, &cluster.SourceType, &cluster.APIServer, &cluster.DisplayName, &cluster.Remark,
		&enabled, &cluster.Status, &cluster.K8sVersion, &cluster.NodeCount, &cluster.NamespaceCount,
		&cluster.LastCheckedAt, &cluster.LastError, &cluster.CreatedAt, &cluster.UpdatedAt, &cluster.DeletedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Cluster{}, ErrNotFound
	}
	if err != nil {
		return models.Cluster{}, fmt.Errorf("scan cluster: %w", err)
	}
	cluster.Enabled = enabled == 1
	return cluster, nil
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
