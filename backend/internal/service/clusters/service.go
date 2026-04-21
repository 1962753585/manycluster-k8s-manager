package clusters

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/credentials"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/health"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/registry"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/models"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/repositories"
	cryptoSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/security/crypto"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/security/validation"
)

type Service struct {
	repo     *repositories.ClusterRepository
	registry *registry.Registry
	crypto   *cryptoSvc.AESGCM
}

func NewService(repo *repositories.ClusterRepository, reg *registry.Registry, crypto *cryptoSvc.AESGCM) *Service {
	return &Service{repo: repo, registry: reg, crypto: crypto}
}

func (s *Service) Create(ctx context.Context, req validation.ClusterCreateRequest) (models.Cluster, error) {
	if err := req.Validate(); err != nil {
		return models.Cluster{}, err
	}

	var (
		payload   []byte
		apiServer string
		err       error
		ctype     string
	)

	switch req.Mode {
	case "kubeconfig":
		payload, apiServer, err = credentials.ParseKubeconfigContexts(req.KubeconfigContent, req.Contexts)
		ctype = "kubeconfig"
	case "token":
		payload, apiServer, err = credentials.ParseTokenInput(req.TokenInput())
		ctype = "token"
	default:
		err = fmt.Errorf("unsupported mode %q", req.Mode)
	}
	if err != nil {
		return models.Cluster{}, err
	}

	checkCtx, cancel := health.TimeoutContext(ctx)
	defer cancel()

	bundle, err := clients.FromCredential(checkCtx, ctype, payload)
	if err != nil {
		return models.Cluster{}, err
	}
	summary, permissions, err := health.Check(checkCtx, bundle)
	if err != nil {
		return models.Cluster{}, err
	}

	now := time.Now().UTC()
	cluster := models.Cluster{
		ID:             uuid.NewString(),
		SourceType:     req.Mode,
		APIServer:      apiServer,
		DisplayName:    req.DisplayName,
		Remark:         req.Remark,
		Enabled:        true,
		Status:         "online",
		K8sVersion:     summary.Version,
		NodeCount:      summary.NodeCount,
		NamespaceCount: summary.NamespaceCount,
		LastCheckedAt:  &now,
		LastError:      "",
		CreatedAt:      now,
		UpdatedAt:      now,
		Labels:         req.Labels,
	}

	envelope, err := s.crypto.Encrypt(payload)
	if err != nil {
		return models.Cluster{}, fmt.Errorf("encrypt credential payload: %w", err)
	}

	credential := models.Credential{
		ClusterID:        cluster.ID,
		CredentialType:   ctype,
		EncryptedPayload: envelope.Ciphertext,
		Nonce:            envelope.Nonce,
		KeyVersion:       envelope.KeyVersion,
		PayloadChecksum:  envelope.Checksum,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.Create(ctx, cluster, credential); err != nil {
		return models.Cluster{}, err
	}
	if err := s.repo.StoreSnapshot(ctx, cluster.ID, summary.ResourceCounts, permissions, cluster, now); err != nil {
		return models.Cluster{}, err
	}
	return cluster, nil
}

func (s *Service) List(ctx context.Context) ([]models.Cluster, error) {
	return s.repo.List(ctx)
}

func (s *Service) Get(ctx context.Context, clusterID string) (models.Cluster, error) {
	cluster, _, err := s.repo.Get(ctx, clusterID)
	return cluster, err
}

func (s *Service) Update(ctx context.Context, clusterID string, req validation.ClusterUpdateRequest) (models.Cluster, error) {
	cluster, _, err := s.repo.Get(ctx, clusterID)
	if err != nil {
		return models.Cluster{}, err
	}
	cluster.DisplayName = req.DisplayName
	cluster.Remark = req.Remark
	cluster.Labels = req.Labels
	cluster.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateMetadata(ctx, cluster); err != nil {
		return models.Cluster{}, err
	}
	return cluster, nil
}

func (s *Service) Delete(ctx context.Context, clusterID string) error {
	s.registry.Evict(clusterID)
	return s.repo.SoftDelete(ctx, clusterID, time.Now().UTC())
}

func (s *Service) SetEnabled(ctx context.Context, clusterID string, enabled bool) (models.Cluster, error) {
	cluster, _, err := s.repo.Get(ctx, clusterID)
	if err != nil {
		return models.Cluster{}, err
	}
	cluster.Enabled = enabled
	cluster.UpdatedAt = time.Now().UTC()
	if !enabled {
		s.registry.Evict(clusterID)
	}
	if err := s.repo.UpdateMetadata(ctx, cluster); err != nil {
		return models.Cluster{}, err
	}
	return cluster, nil
}

func (s *Service) Recheck(ctx context.Context, clusterID string) (models.Cluster, map[string]bool, error) {
	cluster, credential, err := s.repo.Get(ctx, clusterID)
	if err != nil {
		return models.Cluster{}, nil, err
	}

	plain, err := s.crypto.Decrypt(credential.EncryptedPayload, credential.Nonce)
	if err != nil {
		return models.Cluster{}, nil, fmt.Errorf("decrypt credential for recheck: %w", err)
	}

	checkCtx, cancel := health.TimeoutContext(ctx)
	defer cancel()
	bundle, err := clients.FromCredential(checkCtx, credential.CredentialType, plain)
	if err != nil {
		cluster.Status = "offline"
		cluster.LastError = err.Error()
		cluster.UpdatedAt = time.Now().UTC()
		_ = s.repo.UpdateMetadata(ctx, cluster)
		return cluster, nil, err
	}

	summary, permissions, err := health.Check(checkCtx, bundle)
	if err != nil {
		cluster.Status = "offline"
		cluster.LastError = err.Error()
		cluster.UpdatedAt = time.Now().UTC()
		_ = s.repo.UpdateMetadata(ctx, cluster)
		return cluster, nil, err
	}

	now := time.Now().UTC()
	cluster.Status = "online"
	cluster.K8sVersion = summary.Version
	cluster.NodeCount = summary.NodeCount
	cluster.NamespaceCount = summary.NamespaceCount
	cluster.LastCheckedAt = &now
	cluster.LastError = ""
	cluster.UpdatedAt = now

	if err := s.repo.UpdateMetadata(ctx, cluster); err != nil {
		return models.Cluster{}, nil, err
	}
	if err := s.repo.StoreSnapshot(ctx, cluster.ID, summary.ResourceCounts, permissions, cluster, now); err != nil {
		return models.Cluster{}, nil, err
	}

	s.registry.Evict(clusterID)
	return cluster, permissions, nil
}

func (s *Service) Overview(ctx context.Context, clusterID string) (map[string]any, error) {
	cluster, err := s.Get(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	overview := map[string]any{
		"cluster":    cluster,
		"nodes":      []any{},
		"namespaces": []any{},
		"resourceSummary": map[string]any{
			"nodeCount":      cluster.NodeCount,
			"namespaceCount": cluster.NamespaceCount,
		},
	}

	if !cluster.Enabled || cluster.Status != "online" {
		return overview, nil
	}

	bundle, err := s.registry.Resolve(ctx, clusterID)
	if err != nil {
		return overview, nil
	}

	if nodes, err := bundle.Typed.CoreV1().Nodes().List(ctx, metav1.ListOptions{Limit: 200}); err == nil {
		items := make([]map[string]any, 0, len(nodes.Items))
		for _, node := range nodes.Items {
			items = append(items, map[string]any{
				"name":   node.Name,
				"status": nodeReadyStatus(node.Status.Conditions),
			})
		}
		overview["nodes"] = items
	}

	if namespaces, err := bundle.Typed.CoreV1().Namespaces().List(ctx, metav1.ListOptions{Limit: 500}); err == nil {
		items := make([]map[string]any, 0, len(namespaces.Items))
		for _, namespace := range namespaces.Items {
			items = append(items, map[string]any{"name": namespace.Name})
		}
		overview["namespaces"] = items
	}

	return overview, nil
}

func nodeReadyStatus(conditions []corev1.NodeCondition) string {
	for _, condition := range conditions {
		if condition.Type == corev1.NodeReady {
			return string(condition.Status)
		}
	}
	return "Unknown"
}
