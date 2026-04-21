package resources

import (
	"bytes"
	"context"
	"encoding/base64"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/registry"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/yamlapply"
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
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
			"dataKeys":    sortedKeys(item.Data),
			"binaryKeys":  sortedKeys(item.BinaryData),
			"createdAt":   item.CreationTimestamp.UTC(),
		})
	}
	return result, nil
}

func (s *Service) GetConfigMap(ctx context.Context, clusterID, namespace, name string) (map[string]any, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
		"binaryData":  encodeBinaryData(item.BinaryData),
		"createdAt":   item.CreationTimestamp.UTC(),
	}, nil
}

func (s *Service) UpsertConfigMap(ctx context.Context, clusterID string, payload ConfigMapPayload) (*corev1.ConfigMap, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
		BinaryData: decodeBinaryData(payload.BinaryData),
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
	bundle, err := s.registry.Resolve(ctx, clusterID)
	if err != nil {
		return err
	}
	return bundle.Typed.CoreV1().ConfigMaps(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (s *Service) ListSecrets(ctx context.Context, clusterID, namespace, search string) ([]map[string]any, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
			"dataKeys":    sortedKeys(item.Data),
			"createdAt":   item.CreationTimestamp.UTC(),
		})
	}
	return result, nil
}

func (s *Service) GetSecret(ctx context.Context, clusterID, namespace, name string, reveal bool) (map[string]any, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
	bundle, err := s.registry.Resolve(ctx, clusterID)
	if err != nil {
		return err
	}
	return bundle.Typed.CoreV1().Secrets(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (s *Service) ListServices(ctx context.Context, clusterID, namespace, search string) ([]map[string]any, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
			"externalIPs": serviceExternalIPs(item),
			"ports":       item.Spec.Ports,
			"selector":    item.Spec.Selector,
			"createdAt":   item.CreationTimestamp.UTC(),
		})
	}
	return result, nil
}

func (s *Service) GetService(ctx context.Context, clusterID, namespace, name string) (map[string]any, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
		"externalIPs": serviceExternalIPs(*item),
		"ports":       item.Spec.Ports,
		"selector":    item.Spec.Selector,
		"labels":      item.Labels,
		"annotations": item.Annotations,
		"endpoints":   summarizeEndpoints(endpoints),
		"createdAt":   item.CreationTimestamp.UTC(),
	}, nil
}

func (s *Service) UpsertService(ctx context.Context, clusterID string, payload ServicePayload) (*corev1.Service, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
	bundle, err := s.registry.Resolve(ctx, clusterID)
	if err != nil {
		return err
	}
	return bundle.Typed.CoreV1().Services(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (s *Service) ListPVCs(ctx context.Context, clusterID, namespace, search string) ([]map[string]any, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
	claimPods := indexPVCUsage(pods.Items)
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
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
		"pods":         indexPVCUsage(pods.Items)[item.Name],
		"createdAt":    item.CreationTimestamp.UTC(),
	}, nil
}

func (s *Service) CreatePVC(ctx context.Context, clusterID string, req PVCRequest) (*corev1.PersistentVolumeClaim, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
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
			AccessModes:      req.AccessModes,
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
	bundle, err := s.registry.Resolve(ctx, clusterID)
	if err != nil {
		return err
	}
	return bundle.Typed.CoreV1().PersistentVolumeClaims(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (s *Service) ApplyYAML(ctx context.Context, clusterID, defaultNamespace string, content []byte) ([]yamlapply.Result, error) {
	bundle, err := s.registry.Resolve(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	return yamlapply.Apply(ctx, bundle, defaultNamespace, content)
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
	bundle, err := s.registry.Resolve(ctx, clusterID)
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

func sortedKeys[T any](values map[string]T) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func encodeBinaryData(values map[string][]byte) map[string]string {
	result := make(map[string]string, len(values))
	for key, value := range values {
		result[key] = base64.StdEncoding.EncodeToString(value)
	}
	return result
}

func decodeBinaryData(values map[string]string) map[string][]byte {
	result := make(map[string][]byte, len(values))
	for key, value := range values {
		decoded, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			result[key] = []byte(value)
			continue
		}
		result[key] = decoded
	}
	return result
}

func indexPVCUsage(pods []corev1.Pod) map[string][]string {
	result := map[string][]string{}
	for _, pod := range pods {
		for _, volume := range pod.Spec.Volumes {
			if volume.PersistentVolumeClaim == nil {
				continue
			}
			claimName := volume.PersistentVolumeClaim.ClaimName
			result[claimName] = append(result[claimName], pod.Name)
		}
	}
	for claim := range result {
		sort.Strings(result[claim])
	}
	return result
}

func resourceQuantity(value string) (resource.Quantity, error) {
	return resource.ParseQuantity(value)
}

func buildServicePorts(ports []ServicePortSpec) []corev1.ServicePort {
	result := make([]corev1.ServicePort, 0, len(ports))
	for _, port := range ports {
		protocol := corev1.ProtocolTCP
		if port.Protocol != "" {
			protocol = corev1.Protocol(port.Protocol)
		}
		servicePort := corev1.ServicePort{
			Name:       port.Name,
			Protocol:   protocol,
			Port:       port.Port,
			TargetPort: intstrFromInt32(defaultInt32(port.TargetPort, port.Port)),
		}
		if port.NodePort > 0 {
			servicePort.NodePort = port.NodePort
		}
		result = append(result, servicePort)
	}
	return result
}

func serviceExternalIPs(item corev1.Service) []string {
	result := append([]string{}, item.Spec.ExternalIPs...)
	for _, ingress := range item.Status.LoadBalancer.Ingress {
		if ingress.IP != "" {
			result = append(result, ingress.IP)
		}
		if ingress.Hostname != "" {
			result = append(result, ingress.Hostname)
		}
	}
	return result
}

func summarizeEndpoints(endpoints *corev1.Endpoints) []map[string]any {
	if endpoints == nil {
		return nil
	}
	items := make([]map[string]any, 0)
	for _, subset := range endpoints.Subsets {
		for _, address := range subset.Addresses {
			entry := map[string]any{
				"ip": address.IP,
			}
			if address.NodeName != nil {
				entry["nodeName"] = *address.NodeName
			}
			if address.TargetRef != nil {
				entry["targetRef"] = map[string]any{
					"kind": address.TargetRef.Kind,
					"name": address.TargetRef.Name,
				}
			}
			items = append(items, entry)
		}
	}
	return items
}

func defaultInt32(value, fallback int32) int32 {
	if value == 0 {
		return fallback
	}
	return value
}

func intstrFromInt32(value int32) intstr.IntOrString {
	return intstr.FromInt(int(value))
}
