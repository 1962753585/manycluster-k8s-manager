package resources

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

type ServicePortInput struct {
	Name       string
	Protocol   string
	Port       int32
	TargetPort int32
	NodePort   int32
}

func ValidateMetadataMaps(labels, annotations map[string]string) error {
	if err := validateMetadataMap(labels, "label"); err != nil {
		return err
	}
	if err := validateMetadataMap(annotations, "annotation"); err != nil {
		return err
	}
	return nil
}

func ValidateObjectIdentity(name, namespace, field string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%s name is required", field)
	}
	if strings.TrimSpace(namespace) == "" {
		return fmt.Errorf("%s namespace is required", field)
	}
	return nil
}

func SortedKeys[T any](values map[string]T) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func EncodeBinaryData(values map[string][]byte) map[string]string {
	result := make(map[string]string, len(values))
	for key, value := range values {
		result[key] = base64.StdEncoding.EncodeToString(value)
	}
	return result
}

func DecodeBinaryData(values map[string]string) map[string][]byte {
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

func BuildServicePorts(ports []ServicePortInput) []corev1.ServicePort {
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
			TargetPort: intstr.FromInt(int(defaultInt32(port.TargetPort, port.Port))),
		}
		if port.NodePort > 0 {
			servicePort.NodePort = port.NodePort
		}
		result = append(result, servicePort)
	}
	return result
}

func ServiceExternalIPs(item corev1.Service) []string {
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

func SummarizeEndpoints(endpoints *corev1.Endpoints) []map[string]any {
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

func IndexPVCUsage(pods []corev1.Pod) map[string][]string {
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

func defaultInt32(value, fallback int32) int32 {
	if value == 0 {
		return fallback
	}
	return value
}

func validateMetadataMap(values map[string]string, field string) error {
	for key := range values {
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("%s key cannot be empty", field)
		}
	}
	return nil
}
