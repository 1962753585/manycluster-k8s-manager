package resources

import (
	"context"
	"fmt"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
)

var podResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}

type ResourceCounter interface {
	Resource(schema.GroupVersionResource) dynamic.NamespaceableResourceInterface
}

type PVCSummary struct {
	Name             string            `json:"name"`
	Namespace        string            `json:"namespace"`
	Status           string            `json:"status"`
	StorageClassName string            `json:"storageClassName,omitempty"`
	VolumeName       string            `json:"volumeName,omitempty"`
	AccessModes      []string          `json:"accessModes"`
	RequestedStorage string            `json:"requestedStorage,omitempty"`
	Capacity         string            `json:"capacity,omitempty"`
	Labels           map[string]string `json:"labels"`
	CreatedAt        time.Time         `json:"createdAt"`
}

type PVCDetail struct {
	PVCSummary
	BoundPods []PodReference `json:"boundPods"`
}

type PodReference struct {
	Name   string `json:"name"`
	Node   string `json:"node"`
	Status string `json:"status"`
}

type PVCCreateSpec struct {
	Name             string                              `json:"name"`
	StorageClassName string                              `json:"storageClassName,omitempty"`
	AccessModes      []corev1.PersistentVolumeAccessMode `json:"accessModes"`
	RequestedStorage string                              `json:"requestedStorage"`
	Labels           map[string]string                   `json:"labels"`
	Annotations      map[string]string                   `json:"annotations"`
}

func ListPVCs(ctx context.Context, client kubernetes.Interface, namespace string) ([]PVCSummary, error) {
	list, err := client.CoreV1().PersistentVolumeClaims(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list pvcs in namespace %s: %w", namespace, err)
	}

	items := make([]PVCSummary, 0, len(list.Items))
	for _, item := range list.Items {
		items = append(items, summarizePVC(item))
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
	return items, nil
}

func GetPVCDetail(ctx context.Context, client kubernetes.Interface, namespace, name string) (PVCDetail, error) {
	pvc, err := client.CoreV1().PersistentVolumeClaims(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return PVCDetail{}, fmt.Errorf("get pvc %s/%s: %w", namespace, name, err)
	}
	pods, err := podsUsingPVC(ctx, client, namespace, name)
	if err != nil {
		return PVCDetail{}, err
	}
	return PVCDetail{
		PVCSummary: summarizePVC(*pvc),
		BoundPods:  pods,
	}, nil
}

func CreatePVC(ctx context.Context, client kubernetes.Interface, namespace string, spec PVCCreateSpec) (PVCDetail, error) {
	requested, err := resource.ParseQuantity(spec.RequestedStorage)
	if err != nil {
		return PVCDetail{}, err
	}

	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:        spec.Name,
			Labels:      spec.Labels,
			Annotations: spec.Annotations,
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: spec.AccessModes,
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: requested,
				},
			},
		},
	}
	if spec.StorageClassName != "" {
		pvc.Spec.StorageClassName = &spec.StorageClassName
	}

	if _, err := client.CoreV1().PersistentVolumeClaims(namespace).Create(ctx, pvc, metav1.CreateOptions{}); err != nil {
		return PVCDetail{}, fmt.Errorf("create pvc %s/%s: %w", namespace, spec.Name, err)
	}
	return GetPVCDetail(ctx, client, namespace, spec.Name)
}

func DeletePVC(ctx context.Context, client kubernetes.Interface, namespace, name string) error {
	if err := client.CoreV1().PersistentVolumeClaims(namespace).Delete(ctx, name, metav1.DeleteOptions{}); err != nil {
		return fmt.Errorf("delete pvc %s/%s: %w", namespace, name, err)
	}
	return nil
}

func CountResources(ctx context.Context, dynamicClient ResourceCounter, namespace string, resources []schema.GroupVersionResource) (map[string]int, error) {
	counts := make(map[string]int, len(resources))
	for _, resource := range resources {
		list, err := dynamicClient.Resource(resource).Namespace(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			return nil, fmt.Errorf("list %s in namespace %s: %w", resource.Resource, namespace, err)
		}
		counts[resource.Resource] = len(list.Items)
	}
	return counts, nil
}

func summarizePVC(pvc corev1.PersistentVolumeClaim) PVCSummary {
	accessModes := make([]string, 0, len(pvc.Spec.AccessModes))
	for _, mode := range pvc.Spec.AccessModes {
		accessModes = append(accessModes, string(mode))
	}

	summary := PVCSummary{
		Name:        pvc.Name,
		Namespace:   pvc.Namespace,
		Status:      string(pvc.Status.Phase),
		VolumeName:  pvc.Spec.VolumeName,
		AccessModes: accessModes,
		Labels:      pvc.Labels,
		CreatedAt:   pvc.CreationTimestamp.Time.UTC(),
	}
	if pvc.Spec.StorageClassName != nil {
		summary.StorageClassName = *pvc.Spec.StorageClassName
	}
	if quantity, ok := pvc.Spec.Resources.Requests[corev1.ResourceStorage]; ok {
		summary.RequestedStorage = quantity.String()
	}
	if quantity, ok := pvc.Status.Capacity[corev1.ResourceStorage]; ok {
		summary.Capacity = quantity.String()
	}
	return summary
}

func podsUsingPVC(ctx context.Context, client kubernetes.Interface, namespace, pvcName string) ([]PodReference, error) {
	list, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list pods in namespace %s: %w", namespace, err)
	}

	result := make([]PodReference, 0)
	for _, pod := range list.Items {
		for _, volume := range pod.Spec.Volumes {
			if volume.PersistentVolumeClaim == nil || volume.PersistentVolumeClaim.ClaimName != pvcName {
				continue
			}
			result = append(result, PodReference{
				Name:   pod.Name,
				Node:   pod.Spec.NodeName,
				Status: string(pod.Status.Phase),
			})
			break
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result, nil
}
