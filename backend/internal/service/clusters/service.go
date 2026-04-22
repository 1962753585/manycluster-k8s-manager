package clusters

import (
	"context"
	"time"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/registry"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/versioning"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/models"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/repositories"
	cryptoSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/security/crypto"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/security/validation"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/service/support"
)

type Service struct {
	repo     *repositories.ClusterRepository
	registry *registry.Registry
	crypto   *cryptoSvc.AESGCM
}

func NewService(repo *repositories.ClusterRepository, reg *registry.Registry, crypto *cryptoSvc.AESGCM) *Service {
	return &Service{repo: repo, registry: reg, crypto: crypto}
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
		support.AuditFailure("cluster.update", err, zap.String("clusterId", clusterID))
		return models.Cluster{}, err
	}
	support.Audit("cluster.update",
		zap.String("clusterId", cluster.ID),
		zap.String("displayName", cluster.DisplayName),
	)
	return cluster, nil
}

func (s *Service) Delete(ctx context.Context, clusterID string) error {
	s.registry.Evict(clusterID)
	if err := s.repo.SoftDelete(ctx, clusterID, time.Now().UTC()); err != nil {
		support.AuditFailure("cluster.delete", err, zap.String("clusterId", clusterID))
		return err
	}
	support.Audit("cluster.delete", zap.String("clusterId", clusterID))
	return nil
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
		support.AuditFailure("cluster.set_enabled", err, zap.String("clusterId", clusterID), zap.Bool("enabled", enabled))
		return models.Cluster{}, err
	}
	support.Audit("cluster.set_enabled",
		zap.String("clusterId", cluster.ID),
		zap.Bool("enabled", enabled),
	)
	return cluster, nil
}

func (s *Service) Overview(ctx context.Context, clusterID string) (map[string]any, error) {
	cluster, err := s.Get(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	overview := map[string]any{
		"cluster":       cluster,
		"nodes":         []any{},
		"namespaces":    []any{},
		"compatibility": support.CompatibilityPayload(cluster.K8sVersion),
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
	if assessment, err := support.EnsureSupportedCluster(ctx, bundle, "cluster overview"); err != nil {
		overview["compatibility"] = map[string]any{
			"assessment": assessment,
			"matrix":     versioning.Matrix(),
			"error":      err.Error(),
		}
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

func (s *Service) markClusterOffline(ctx context.Context, cluster *models.Cluster, cause error) {
	cluster.Status = "offline"
	cluster.LastError = cause.Error()
	cluster.UpdatedAt = time.Now().UTC()
	_ = s.repo.UpdateMetadata(ctx, *cluster)
}
