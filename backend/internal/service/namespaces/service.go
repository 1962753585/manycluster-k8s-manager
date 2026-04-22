package namespaces

import (
	"context"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/resources"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/service/support"
)

type clusterResolver interface {
	Resolve(ctx context.Context, clusterID string) (*clients.Bundle, error)
}

type Service struct {
	resolver clusterResolver
}

type NamespaceCreateRequest struct {
	Name        string            `json:"name"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
}

type NamespaceUpdateRequest struct {
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
}

type PVCCreateRequest struct {
	Name             string            `json:"name"`
	StorageClassName string            `json:"storageClassName,omitempty"`
	AccessModes      []string          `json:"accessModes"`
	RequestedStorage string            `json:"requestedStorage"`
	Labels           map[string]string `json:"labels"`
	Annotations      map[string]string `json:"annotations"`
}

func NewService(resolver clusterResolver) *Service {
	return &Service{resolver: resolver}
}

func (s *Service) List(ctx context.Context, clusterID string) ([]resources.NamespaceSummary, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "list namespaces")
	if err != nil {
		return nil, err
	}
	return resources.ListNamespaces(ctx, bundle.Typed)
}

func (s *Service) Create(ctx context.Context, clusterID string, req NamespaceCreateRequest) (resources.NamespaceSummary, error) {
	if err := req.Validate(); err != nil {
		return resources.NamespaceSummary{}, err
	}
	bundle, err := s.resolveCompatible(ctx, clusterID, "create namespace")
	if err != nil {
		return resources.NamespaceSummary{}, err
	}
	return resources.CreateNamespace(ctx, bundle.Typed, req.Name, req.Labels, req.Annotations)
}

func (s *Service) Update(ctx context.Context, clusterID, namespace string, req NamespaceUpdateRequest) (resources.NamespaceSummary, error) {
	if err := req.Validate(); err != nil {
		return resources.NamespaceSummary{}, err
	}
	bundle, err := s.resolveCompatible(ctx, clusterID, "update namespace")
	if err != nil {
		return resources.NamespaceSummary{}, err
	}
	return resources.UpdateNamespace(ctx, bundle.Typed, namespace, req.Labels, req.Annotations)
}

func (s *Service) Overview(ctx context.Context, clusterID, namespace string) (resources.NamespaceOverview, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "namespace overview")
	if err != nil {
		return resources.NamespaceOverview{}, err
	}
	return resources.GetNamespaceOverview(ctx, bundle.Typed, bundle.Dynamic, namespace)
}

func (s *Service) DeleteRisk(ctx context.Context, clusterID, namespace string) (resources.NamespaceDeleteRisk, error) {
	overview, err := s.Overview(ctx, clusterID, namespace)
	if err != nil {
		return resources.NamespaceDeleteRisk{}, err
	}
	return overview.DeleteRisk, nil
}

func (s *Service) Delete(ctx context.Context, clusterID, namespace string) error {
	bundle, err := s.resolveCompatible(ctx, clusterID, "delete namespace")
	if err != nil {
		return err
	}
	return resources.DeleteNamespace(ctx, bundle.Typed, namespace)
}

func (s *Service) ListPVCs(ctx context.Context, clusterID, namespace string) ([]resources.PVCSummary, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "list pvc")
	if err != nil {
		return nil, err
	}
	return resources.ListPVCs(ctx, bundle.Typed, namespace)
}

func (s *Service) GetPVC(ctx context.Context, clusterID, namespace, name string) (resources.PVCDetail, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "get pvc")
	if err != nil {
		return resources.PVCDetail{}, err
	}
	return resources.GetPVCDetail(ctx, bundle.Typed, namespace, name)
}

func (s *Service) CreatePVC(ctx context.Context, clusterID, namespace string, req PVCCreateRequest) (resources.PVCDetail, error) {
	spec, err := req.toSpec()
	if err != nil {
		return resources.PVCDetail{}, err
	}
	bundle, err := s.resolveCompatible(ctx, clusterID, "create pvc")
	if err != nil {
		return resources.PVCDetail{}, err
	}
	return resources.CreatePVC(ctx, bundle.Typed, namespace, spec)
}

func (s *Service) DeletePVC(ctx context.Context, clusterID, namespace, name string) error {
	bundle, err := s.resolveCompatible(ctx, clusterID, "delete pvc")
	if err != nil {
		return err
	}
	return resources.DeletePVC(ctx, bundle.Typed, namespace, name)
}

func (r NamespaceCreateRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("namespace name is required")
	}
	return validateMetadataMaps(r.Labels, r.Annotations)
}

func (r NamespaceUpdateRequest) Validate() error {
	return validateMetadataMaps(r.Labels, r.Annotations)
}

func (r PVCCreateRequest) toSpec() (resources.PVCCreateSpec, error) {
	if strings.TrimSpace(r.Name) == "" {
		return resources.PVCCreateSpec{}, fmt.Errorf("pvc name is required")
	}
	if strings.TrimSpace(r.RequestedStorage) == "" {
		return resources.PVCCreateSpec{}, fmt.Errorf("requestedStorage is required")
	}
	if _, err := resource.ParseQuantity(r.RequestedStorage); err != nil {
		return resources.PVCCreateSpec{}, fmt.Errorf("invalid requestedStorage: %w", err)
	}
	if err := validateMetadataMaps(r.Labels, r.Annotations); err != nil {
		return resources.PVCCreateSpec{}, err
	}
	accessModes, err := accessModesFromStrings(r.AccessModes)
	if err != nil {
		return resources.PVCCreateSpec{}, err
	}
	return resources.PVCCreateSpec{
		Name:             r.Name,
		StorageClassName: r.StorageClassName,
		AccessModes:      accessModes,
		RequestedStorage: r.RequestedStorage,
		Labels:           r.Labels,
		Annotations:      r.Annotations,
	}, nil
}

func accessModesFromStrings(values []string) ([]corev1.PersistentVolumeAccessMode, error) {
	if len(values) == 0 {
		return []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce}, nil
	}
	modes := make([]corev1.PersistentVolumeAccessMode, 0, len(values))
	for _, value := range values {
		switch strings.TrimSpace(value) {
		case string(corev1.ReadWriteOnce):
			modes = append(modes, corev1.ReadWriteOnce)
		case string(corev1.ReadOnlyMany):
			modes = append(modes, corev1.ReadOnlyMany)
		case string(corev1.ReadWriteMany):
			modes = append(modes, corev1.ReadWriteMany)
		case string(corev1.ReadWriteOncePod):
			modes = append(modes, corev1.ReadWriteOncePod)
		default:
			return nil, fmt.Errorf("unsupported access mode %q", value)
		}
	}
	return modes, nil
}

func validateMetadataMaps(labels, annotations map[string]string) error {
	if err := validateMetadataMap(labels, "label"); err != nil {
		return err
	}
	if err := validateMetadataMap(annotations, "annotation"); err != nil {
		return err
	}
	return nil
}

func validateMetadataMap(values map[string]string, field string) error {
	for key := range values {
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("%s key cannot be empty", field)
		}
	}
	return nil
}

func IsNotFound(err error) bool {
	return apierrors.IsNotFound(err)
}

func (s *Service) resolveCompatible(ctx context.Context, clusterID, operation string) (*clients.Bundle, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	if _, err := support.EnsureSupportedCluster(ctx, bundle, operation); err != nil {
		return nil, err
	}
	return bundle, nil
}
