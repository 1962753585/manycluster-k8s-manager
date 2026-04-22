package workloads

import (
	"context"
	"fmt"
	"strings"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/service/support"
)

type clusterResolver interface {
	Resolve(ctx context.Context, clusterID string) (*clients.Bundle, error)
}

type Service struct {
	resolver clusterResolver
}

type PodService struct {
	resolver clusterResolver
}

type WorkloadSummary struct {
	Kind      string    `json:"kind"`
	Name      string    `json:"name"`
	Namespace string    `json:"namespace"`
	Status    string    `json:"status"`
	Replicas  int32     `json:"replicas,omitempty"`
	Ready     int32     `json:"ready,omitempty"`
	Images    []string  `json:"images,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type ContainerSummary struct {
	Name     string                 `json:"name"`
	Image    string                 `json:"image"`
	Ports    []corev1.ContainerPort `json:"ports,omitempty"`
	Requests corev1.ResourceList    `json:"requests,omitempty"`
	Limits   corev1.ResourceList    `json:"limits,omitempty"`
}

type PodSummary struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	NodeName  string    `json:"nodeName,omitempty"`
	PodIP     string    `json:"podIP,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type EventSummary struct {
	Type      string    `json:"type,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	Message   string    `json:"message,omitempty"`
	Count     int32     `json:"count,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

type WorkloadDetail struct {
	Summary     WorkloadSummary    `json:"summary"`
	Labels      map[string]string  `json:"labels,omitempty"`
	Annotations map[string]string  `json:"annotations,omitempty"`
	Strategy    any                `json:"strategy,omitempty"`
	Containers  []ContainerSummary `json:"containers,omitempty"`
	Pods        []PodSummary       `json:"pods,omitempty"`
	Events      []EventSummary     `json:"events,omitempty"`
}

type PodDetail struct {
	Name       string             `json:"name"`
	Namespace  string             `json:"namespace"`
	Status     string             `json:"status"`
	NodeName   string             `json:"nodeName,omitempty"`
	PodIP      string             `json:"podIP,omitempty"`
	Labels     map[string]string  `json:"labels,omitempty"`
	CreatedAt  time.Time          `json:"createdAt"`
	Containers []ContainerSummary `json:"containers,omitempty"`
	Events     []EventSummary     `json:"events,omitempty"`
}

func NewService(resolver clusterResolver) *Service {
	return &Service{resolver: resolver}
}

func NewPodService(resolver clusterResolver) *PodService {
	return &PodService{resolver: resolver}
}

func IsNotFound(err error) bool {
	return apierrors.IsNotFound(err)
}

func summarizeContainers(containers []corev1.Container) []ContainerSummary {
	items := make([]ContainerSummary, 0, len(containers))
	for _, container := range containers {
		items = append(items, ContainerSummary{
			Name:     container.Name,
			Image:    container.Image,
			Ports:    container.Ports,
			Requests: container.Resources.Requests,
			Limits:   container.Resources.Limits,
		})
	}
	return items
}

func deploymentSummary(item appsv1.Deployment) WorkloadSummary {
	return WorkloadSummary{
		Kind:      "Deployment",
		Name:      item.Name,
		Namespace: item.Namespace,
		Status:    deploymentStatus(item),
		Replicas:  int32Value(item.Spec.Replicas),
		Ready:     item.Status.ReadyReplicas,
		Images:    images(item.Spec.Template.Spec.Containers),
		CreatedAt: item.CreationTimestamp.Time.UTC(),
	}
}

func statefulSetSummary(item appsv1.StatefulSet) WorkloadSummary {
	return WorkloadSummary{
		Kind:      "StatefulSet",
		Name:      item.Name,
		Namespace: item.Namespace,
		Status:    statefulSetStatus(item),
		Replicas:  int32Value(item.Spec.Replicas),
		Ready:     item.Status.ReadyReplicas,
		Images:    images(item.Spec.Template.Spec.Containers),
		CreatedAt: item.CreationTimestamp.Time.UTC(),
	}
}

func daemonSetSummary(item appsv1.DaemonSet) WorkloadSummary {
	return WorkloadSummary{
		Kind:      "DaemonSet",
		Name:      item.Name,
		Namespace: item.Namespace,
		Status:    daemonSetStatus(item),
		Replicas:  item.Status.DesiredNumberScheduled,
		Ready:     item.Status.NumberReady,
		Images:    images(item.Spec.Template.Spec.Containers),
		CreatedAt: item.CreationTimestamp.Time.UTC(),
	}
}

func jobSummary(item batchv1.Job) WorkloadSummary {
	return WorkloadSummary{
		Kind:      "Job",
		Name:      item.Name,
		Namespace: item.Namespace,
		Status:    jobStatus(item),
		Replicas:  item.Status.Active + item.Status.Succeeded + item.Status.Failed,
		Ready:     item.Status.Active,
		Images:    images(item.Spec.Template.Spec.Containers),
		CreatedAt: item.CreationTimestamp.Time.UTC(),
	}
}

func cronJobSummary(item batchv1.CronJob) WorkloadSummary {
	return WorkloadSummary{
		Kind:      "CronJob",
		Name:      item.Name,
		Namespace: item.Namespace,
		Status:    cronJobStatus(item),
		Images:    images(item.Spec.JobTemplate.Spec.Template.Spec.Containers),
		CreatedAt: item.CreationTimestamp.Time.UTC(),
	}
}

func deploymentStatus(item appsv1.Deployment) string {
	if item.Status.AvailableReplicas < int32Value(item.Spec.Replicas) {
		return "Progressing"
	}
	return "Healthy"
}

func statefulSetStatus(item appsv1.StatefulSet) string {
	if item.Status.ReadyReplicas < int32Value(item.Spec.Replicas) {
		return "Progressing"
	}
	return "Healthy"
}

func daemonSetStatus(item appsv1.DaemonSet) string {
	if item.Status.NumberReady < item.Status.DesiredNumberScheduled {
		return "Progressing"
	}
	return "Healthy"
}

func jobStatus(item batchv1.Job) string {
	for _, condition := range item.Status.Conditions {
		if condition.Type == batchv1.JobFailed && condition.Status == corev1.ConditionTrue {
			return "Failed"
		}
		if condition.Type == batchv1.JobComplete && condition.Status == corev1.ConditionTrue {
			return "Completed"
		}
	}
	if item.Status.Active > 0 {
		return "Running"
	}
	return "Pending"
}

func cronJobStatus(item batchv1.CronJob) string {
	if item.Spec.Suspend != nil && *item.Spec.Suspend {
		return "Suspended"
	}
	return "Scheduled"
}

func images(containers []corev1.Container) []string {
	result := make([]string, 0, len(containers))
	for _, container := range containers {
		result = append(result, container.Image)
	}
	return result
}

func normalizeKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "":
		return ""
	case "deployment", "deployments":
		return "Deployment"
	case "statefulset", "statefulsets":
		return "StatefulSet"
	case "daemonset", "daemonsets":
		return "DaemonSet"
	case "job", "jobs":
		return "Job"
	case "cronjob", "cronjobs":
		return "CronJob"
	default:
		return kind
	}
}

func restartTemplate(meta *metav1.ObjectMeta, value string) {
	if meta.Annotations == nil {
		meta.Annotations = make(map[string]string)
	}
	meta.Annotations["kubectl.kubernetes.io/restartedAt"] = value
}

func matchesStatus(status, filter string) bool {
	filter = strings.ToLower(strings.TrimSpace(filter))
	if filter == "" || filter == "all" {
		return true
	}
	if filter == "abnormal" {
		return strings.ToLower(status) != "healthy" &&
			strings.ToLower(status) != "running" &&
			strings.ToLower(status) != "completed" &&
			strings.ToLower(status) != "scheduled"
	}
	return strings.EqualFold(status, filter)
}

func deploymentRevision(item appsv1.ReplicaSet) int64 {
	value := item.Annotations["deployment.kubernetes.io/revision"]
	var revision int64
	fmt.Sscanf(value, "%d", &revision)
	return revision
}

func int32Value(value *int32) int32 {
	if value == nil {
		return 0
	}
	return *value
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

func (s *PodService) resolveCompatible(ctx context.Context, clusterID, operation string) (*clients.Bundle, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	if _, err := support.EnsureSupportedCluster(ctx, bundle, operation); err != nil {
		return nil, err
	}
	return bundle, nil
}
