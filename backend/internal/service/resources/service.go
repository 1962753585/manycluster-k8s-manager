package resources

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/registry"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
	k8sresources "github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/resources"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/yamlapply"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/service/support"
)

type Service struct {
	registry *registry.Registry
}

type ConfigMapPayload struct {
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	Data        map[string]string `json:"data"`
	BinaryData  map[string]string `json:"binaryData"`
}

type SecretPayload struct {
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace"`
	Type        corev1.SecretType `json:"type"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	StringData  map[string]string `json:"stringData"`
}

type ServicePayload struct {
	Name        string             `json:"name"`
	Namespace   string             `json:"namespace"`
	Type        corev1.ServiceType `json:"type"`
	Labels      map[string]string  `json:"labels"`
	Annotations map[string]string  `json:"annotations"`
	Selector    map[string]string  `json:"selector"`
	Ports       []ServicePortSpec  `json:"ports"`
}

type ServicePortSpec struct {
	Name       string `json:"name"`
	Protocol   string `json:"protocol"`
	Port       int32  `json:"port"`
	TargetPort int32  `json:"targetPort"`
	NodePort   int32  `json:"nodePort"`
}

type PVCRequest struct {
	Name             string                              `json:"name"`
	Namespace        string                              `json:"namespace"`
	Labels           map[string]string                   `json:"labels"`
	Annotations      map[string]string                   `json:"annotations"`
	StorageClassName *string                             `json:"storageClassName"`
	AccessModes      []corev1.PersistentVolumeAccessMode `json:"accessModes"`
	RequestedStorage string                              `json:"requestedStorage"`
}

func NewService(reg *registry.Registry) *Service {
	return &Service{registry: reg}
}

func (s *Service) ListConfigMaps(ctx context.Context, clusterID, namespace, search string) ([]map[string]any, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "list configmaps")
	if err != nil {
		return nil, err
	}
	items, err := bundle.Typed.CoreV1().ConfigMaps(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0, len(items.Items))
	for _, item := range items.Items {
		if !matchesSearch(item.Name, search) {
			continue
		}
		result = append(result, map[string]any{
			"name":        item.Name,
			"namespace":   item.Namespace,
			"labels":      item.Labels,
			"annotations": item.Annotations,
			"dataKeys":    k8sresources.SortedKeys(item.Data),
			"binaryKeys":  k8sresources.SortedKeys(item.BinaryData),
			"createdAt":   item.CreationTimestamp.UTC(),
		})
	}
	return result, nil
}

func (s *Service) GetConfigMap(ctx context.Context, clusterID, namespace, name string) (map[string]any, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "get configmap")
	if err != nil {
		return nil, err
	}
	item, err := bundle.Typed.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"name":        item.Name,
		"namespace":   item.Namespace,
		"labels":      item.Labels,
		"annotations": item.Annotations,
		"data":        item.Data,
		"binaryData":  k8sresources.EncodeBinaryData(item.BinaryData),
		"createdAt":   item.CreationTimestamp.UTC(),
	}, nil
}

func (s *Service) UpsertConfigMap(ctx context.Context, clusterID string, payload ConfigMapPayload) (*corev1.ConfigMap, error) {
	if err := validateConfigMapPayload(payload); err != nil {
		return nil, err
	}
	bundle, err := s.resolveCompatible(ctx, clusterID, "upsert configmap")
	if err != nil {
		return nil, err
	}
	object := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:        payload.Name,
			Namespace:   payload.Namespace,
			Labels:      payload.Labels,
			Annotations: payload.Annotations,
		},
		Data:       payload.Data,
		BinaryData: k8sresources.DecodeBinaryData(payload.BinaryData),
	}
	current, err := bundle.Typed.CoreV1().ConfigMaps(payload.Namespace).Get(ctx, payload.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return bundle.Typed.CoreV1().ConfigMaps(payload.Namespace).Create(ctx, object, metav1.CreateOptions{})
	}
	if err != nil {
		return nil, err
	}
	object.ResourceVersion = current.ResourceVersion
	return bundle.Typed.CoreV1().ConfigMaps(payload.Namespace).Update(ctx, object, metav1.UpdateOptions{})
}

func (s *Service) DeleteConfigMap(ctx context.Context, clusterID, namespace, name string) error {
	bundle, err := s.resolveCompatible(ctx, clusterID, "delete configmap")
	if err != nil {
		return err
	}
	return bundle.Typed.CoreV1().ConfigMaps(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (s *Service) ListSecrets(ctx context.Context, clusterID, namespace, search string) ([]map[string]any, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "list secrets")
	if err != nil {
		return nil, err
	}
	items, err := bundle.Typed.CoreV1().Secrets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0, len(items.Items))
	for _, item := range items.Items {
		if !matchesSearch(item.Name, search) {
			continue
		}
		result = append(result, map[string]any{
			"name":        item.Name,
			"namespace":   item.Namespace,
			"type":        string(item.Type),
			"labels":      item.Labels,
			"annotations": item.Annotations,
			"dataKeys":    k8sresources.SortedKeys(item.Data),
			"createdAt":   item.CreationTimestamp.UTC(),
		})
	}
	return result, nil
}

func (s *Service) GetSecret(ctx context.Context, clusterID, namespace, name string, reveal bool) (map[string]any, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "get secret")
	if err != nil {
		return nil, err
	}
	item, err := bundle.Typed.CoreV1().Secrets(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	data := make(map[string]string, len(item.Data))
	for key, value := range item.Data {
		if reveal {
			data[key] = base64.StdEncoding.EncodeToString(value)
			continue
		}
		data[key] = "******"
	}
	return map[string]any{
		"name":        item.Name,
		"namespace":   item.Namespace,
		"type":        string(item.Type),
		"labels":      item.Labels,
		"annotations": item.Annotations,
		"data":        data,
		"createdAt":   item.CreationTimestamp.UTC(),
	}, nil
}

func (s *Service) UpsertSecret(ctx context.Context, clusterID string, payload SecretPayload) (*corev1.Secret, error) {
	if err := validateSecretPayload(payload); err != nil {
		return nil, err
	}
	bundle, err := s.resolveCompatible(ctx, clusterID, "upsert secret")
	if err != nil {
		return nil, err
	}
	secretType := payload.Type
	if secretType == "" {
		secretType = corev1.SecretTypeOpaque
	}
	object := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:        payload.Name,
			Namespace:   payload.Namespace,
			Labels:      payload.Labels,
			Annotations: payload.Annotations,
		},
		Type:       secretType,
		StringData: payload.StringData,
	}
	current, err := bundle.Typed.CoreV1().Secrets(payload.Namespace).Get(ctx, payload.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return bundle.Typed.CoreV1().Secrets(payload.Namespace).Create(ctx, object, metav1.CreateOptions{})
	}
	if err != nil {
		return nil, err
	}
	object.ResourceVersion = current.ResourceVersion
	return bundle.Typed.CoreV1().Secrets(payload.Namespace).Update(ctx, object, metav1.UpdateOptions{})
}

func (s *Service) DeleteSecret(ctx context.Context, clusterID, namespace, name string) error {
	bundle, err := s.resolveCompatible(ctx, clusterID, "delete secret")
	if err != nil {
		return err
	}
	return bundle.Typed.CoreV1().Secrets(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (s *Service) ListServices(ctx context.Context, clusterID, namespace, search string) ([]map[string]any, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "list services")
	if err != nil {
		return nil, err
	}
	items, err := bundle.Typed.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0, len(items.Items))
	for _, item := range items.Items {
		if !matchesSearch(item.Name, search) {
			continue
		}
		result = append(result, map[string]any{
			"name":        item.Name,
			"namespace":   item.Namespace,
			"type":        item.Spec.Type,
			"clusterIP":   item.Spec.ClusterIP,
			"externalIPs": k8sresources.ServiceExternalIPs(item),
			"ports":       item.Spec.Ports,
			"selector":    item.Spec.Selector,
			"createdAt":   item.CreationTimestamp.UTC(),
		})
	}
	return result, nil
}

func (s *Service) GetService(ctx context.Context, clusterID, namespace, name string) (map[string]any, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "get service")
	if err != nil {
		return nil, err
	}
	item, err := bundle.Typed.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	endpoints, err := bundle.Typed.CoreV1().Endpoints(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return nil, err
	}
	return map[string]any{
		"name":        item.Name,
		"namespace":   item.Namespace,
		"type":        item.Spec.Type,
		"clusterIP":   item.Spec.ClusterIP,
		"externalIPs": k8sresources.ServiceExternalIPs(*item),
		"ports":       item.Spec.Ports,
		"selector":    item.Spec.Selector,
		"labels":      item.Labels,
		"annotations": item.Annotations,
		"endpoints":   k8sresources.SummarizeEndpoints(endpoints),
		"createdAt":   item.CreationTimestamp.UTC(),
	}, nil
}

func (s *Service) UpsertService(ctx context.Context, clusterID string, payload ServicePayload) (*corev1.Service, error) {
	if err := validateServicePayload(payload); err != nil {
		return nil, err
	}
	bundle, err := s.resolveCompatible(ctx, clusterID, "upsert service")
	if err != nil {
		return nil, err
	}
	object := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:        payload.Name,
			Namespace:   payload.Namespace,
			Labels:      payload.Labels,
			Annotations: payload.Annotations,
		},
		Spec: corev1.ServiceSpec{
			Type:     payload.Type,
			Selector: payload.Selector,
			Ports:    buildServicePorts(payload.Ports),
		},
	}
	if object.Spec.Type == "" {
		object.Spec.Type = corev1.ServiceTypeClusterIP
	}
	current, err := bundle.Typed.CoreV1().Services(payload.Namespace).Get(ctx, payload.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return bundle.Typed.CoreV1().Services(payload.Namespace).Create(ctx, object, metav1.CreateOptions{})
	}
	if err != nil {
		return nil, err
	}
	object.ResourceVersion = current.ResourceVersion
	object.Spec.ClusterIP = current.Spec.ClusterIP
	object.Spec.ClusterIPs = current.Spec.ClusterIPs
	object.Spec.IPFamilies = current.Spec.IPFamilies
	object.Spec.IPFamilyPolicy = current.Spec.IPFamilyPolicy
	object.Spec.InternalTrafficPolicy = current.Spec.InternalTrafficPolicy
	object.Spec.AllocateLoadBalancerNodePorts = current.Spec.AllocateLoadBalancerNodePorts
	object.Spec.HealthCheckNodePort = current.Spec.HealthCheckNodePort
	return bundle.Typed.CoreV1().Services(payload.Namespace).Update(ctx, object, metav1.UpdateOptions{})
}

func (s *Service) DeleteService(ctx context.Context, clusterID, namespace, name string) error {
	bundle, err := s.resolveCompatible(ctx, clusterID, "delete service")
	if err != nil {
		return err
	}
	return bundle.Typed.CoreV1().Services(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (s *Service) ListPVCs(ctx context.Context, clusterID, namespace, search string) ([]map[string]any, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "list pvc")
	if err != nil {
		return nil, err
	}
	pvcs, err := bundle.Typed.CoreV1().PersistentVolumeClaims(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	pods, err := bundle.Typed.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	claimPods := k8sresources.IndexPVCUsage(pods.Items)
	result := make([]map[string]any, 0, len(pvcs.Items))
	for _, item := range pvcs.Items {
		if !matchesSearch(item.Name, search) {
			continue
		}
		storageClass := ""
		if item.Spec.StorageClassName != nil {
			storageClass = *item.Spec.StorageClassName
		}
		result = append(result, map[string]any{
			"name":         item.Name,
			"namespace":    item.Namespace,
			"status":       item.Status.Phase,
			"capacity":     item.Status.Capacity.Storage().String(),
			"storageClass": storageClass,
			"volumeName":   item.Spec.VolumeName,
			"pods":         claimPods[item.Name],
			"createdAt":    item.CreationTimestamp.UTC(),
		})
	}
	return result, nil
}

func (s *Service) GetPVC(ctx context.Context, clusterID, namespace, name string) (map[string]any, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "get pvc")
	if err != nil {
		return nil, err
	}
	item, err := bundle.Typed.CoreV1().PersistentVolumeClaims(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	pods, err := bundle.Typed.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	storageClass := ""
	if item.Spec.StorageClassName != nil {
		storageClass = *item.Spec.StorageClassName
	}
	return map[string]any{
		"name":         item.Name,
		"namespace":    item.Namespace,
		"status":       item.Status.Phase,
		"capacity":     item.Status.Capacity.Storage().String(),
		"storageClass": storageClass,
		"accessModes":  item.Spec.AccessModes,
		"volumeName":   item.Spec.VolumeName,
		"pods":         k8sresources.IndexPVCUsage(pods.Items)[item.Name],
		"createdAt":    item.CreationTimestamp.UTC(),
	}, nil
}

func (s *Service) CreatePVC(ctx context.Context, clusterID string, req PVCRequest) (*corev1.PersistentVolumeClaim, error) {
	if err := validatePVCRequest(req); err != nil {
		return nil, err
	}
	bundle, err := s.resolveCompatible(ctx, clusterID, "create pvc")
	if err != nil {
		return nil, err
	}
	quantity, err := resourceQuantity(req.RequestedStorage)
	if err != nil {
		return nil, err
	}
	object := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:        req.Name,
			Namespace:   req.Namespace,
			Labels:      req.Labels,
			Annotations: req.Annotations,
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes:      defaultPVCAccessModes(req.AccessModes),
			StorageClassName: req.StorageClassName,
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: quantity,
				},
			},
		},
	}
	return bundle.Typed.CoreV1().PersistentVolumeClaims(req.Namespace).Create(ctx, object, metav1.CreateOptions{})
}

func (s *Service) DeletePVC(ctx context.Context, clusterID, namespace, name string) error {
	bundle, err := s.resolveCompatible(ctx, clusterID, "delete pvc")
	if err != nil {
		return err
	}
	return bundle.Typed.CoreV1().PersistentVolumeClaims(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (s *Service) ApplyYAML(ctx context.Context, clusterID, defaultNamespace string, content []byte) ([]yamlapply.Result, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "apply yaml")
	if err != nil {
		return nil, err
	}
	return yamlapply.Apply(ctx, bundle, defaultNamespace, content)
}

func (s *Service) ValidateYAML(ctx context.Context, clusterID, defaultNamespace string, content []byte) ([]yamlapply.ValidationResult, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "validate yaml")
	if err != nil {
		return nil, err
	}
	return yamlapply.Validate(ctx, bundle, defaultNamespace, content)
}

func (s *Service) FormatYAML(content []byte) (string, error) {
	var parsed any
	if err := yaml.Unmarshal(content, &parsed); err != nil {
		return "", err
	}
	formatted, err := yaml.Marshal(parsed)
	if err != nil {
		return "", err
	}
	return string(bytes.TrimSpace(formatted)) + "\n", nil
}

func (s *Service) ExportYAML(ctx context.Context, clusterID, namespace, kind, name string) (string, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "export yaml")
	if err != nil {
		return "", err
	}
	object, err := yamlapply.Export(ctx, bundle, namespace, kind, name)
	if err != nil {
		return "", err
	}
	data, err := yaml.Marshal(object.Object)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func matchesSearch(name, search string) bool {
	if strings.TrimSpace(search) == "" {
		return true
	}
	return strings.Contains(strings.ToLower(name), strings.ToLower(strings.TrimSpace(search)))
}

func resourceQuantity(value string) (resource.Quantity, error) {
	return resource.ParseQuantity(value)
}

func buildServicePorts(ports []ServicePortSpec) []corev1.ServicePort {
	inputs := make([]k8sresources.ServicePortInput, 0, len(ports))
	for _, port := range ports {
		inputs = append(inputs, k8sresources.ServicePortInput{
			Name:       port.Name,
			Protocol:   port.Protocol,
			Port:       port.Port,
			TargetPort: port.TargetPort,
			NodePort:   port.NodePort,
		})
	}
	return k8sresources.BuildServicePorts(inputs)
}

func validateConfigMapPayload(payload ConfigMapPayload) error {
	if err := k8sresources.ValidateObjectIdentity(payload.Name, payload.Namespace, "configmap"); err != nil {
		return err
	}
	return k8sresources.ValidateMetadataMaps(payload.Labels, payload.Annotations)
}

func validateSecretPayload(payload SecretPayload) error {
	if err := k8sresources.ValidateObjectIdentity(payload.Name, payload.Namespace, "secret"); err != nil {
		return err
	}
	return k8sresources.ValidateMetadataMaps(payload.Labels, payload.Annotations)
}

func validateServicePayload(payload ServicePayload) error {
	if err := k8sresources.ValidateObjectIdentity(payload.Name, payload.Namespace, "service"); err != nil {
		return err
	}
	if len(payload.Ports) == 0 {
		return fmt.Errorf("service ports are required")
	}
	for _, port := range payload.Ports {
		if port.Port <= 0 {
			return fmt.Errorf("service port must be greater than zero")
		}
	}
	return k8sresources.ValidateMetadataMaps(payload.Labels, payload.Annotations)
}

func validatePVCRequest(req PVCRequest) error {
	if err := k8sresources.ValidateObjectIdentity(req.Name, req.Namespace, "persistentvolumeclaim"); err != nil {
		return err
	}
	if strings.TrimSpace(req.RequestedStorage) == "" {
		return fmt.Errorf("requestedStorage is required")
	}
	if _, err := resourceQuantity(req.RequestedStorage); err != nil {
		return fmt.Errorf("invalid requestedStorage: %w", err)
	}
	return k8sresources.ValidateMetadataMaps(req.Labels, req.Annotations)
}

func defaultPVCAccessModes(modes []corev1.PersistentVolumeAccessMode) []corev1.PersistentVolumeAccessMode {
	if len(modes) == 0 {
		return []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce}
	}
	return modes
}

func (s *Service) resolveCompatible(ctx context.Context, clusterID, operation string) (*clients.Bundle, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	if _, err := support.EnsureSupportedCluster(ctx, bundle, operation); err != nil {
		return nil, err
	}
	return bundle, nil
}
