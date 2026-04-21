package workloads

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	appsv1 "k8s.io/api/apps/v1"
	autoscalingv1 "k8s.io/api/autoscaling/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/restmapper"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
	podlogs "github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/logs"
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

func (s *Service) List(ctx context.Context, clusterID, namespace, kind, status string) ([]WorkloadSummary, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return nil, err
	}

	requestedKind := normalizeKind(kind)
	var items []WorkloadSummary
	if requestedKind == "" || requestedKind == "Deployment" {
		list, err := bundle.Typed.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		for _, item := range list.Items {
			items = append(items, deploymentSummary(item))
		}
	}
	if requestedKind == "" || requestedKind == "StatefulSet" {
		list, err := bundle.Typed.AppsV1().StatefulSets(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		for _, item := range list.Items {
			items = append(items, statefulSetSummary(item))
		}
	}
	if requestedKind == "" || requestedKind == "DaemonSet" {
		list, err := bundle.Typed.AppsV1().DaemonSets(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		for _, item := range list.Items {
			items = append(items, daemonSetSummary(item))
		}
	}
	if requestedKind == "" || requestedKind == "Job" {
		list, err := bundle.Typed.BatchV1().Jobs(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		for _, item := range list.Items {
			items = append(items, jobSummary(item))
		}
	}
	if requestedKind == "" || requestedKind == "CronJob" {
		list, err := bundle.Typed.BatchV1().CronJobs(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		for _, item := range list.Items {
			items = append(items, cronJobSummary(item))
		}
	}
	if requestedKind != "" && len(items) == 0 {
		return nil, fmt.Errorf("unsupported workload kind %q", kind)
	}

	filtered := items[:0]
	for _, item := range items {
		if matchesStatus(item.Status, status) {
			filtered = append(filtered, item)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].Kind == filtered[j].Kind {
			return filtered[i].Name < filtered[j].Name
		}
		return filtered[i].Kind < filtered[j].Kind
	})
	return filtered, nil
}

func (s *Service) Get(ctx context.Context, clusterID, namespace, kind, name string) (WorkloadDetail, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return WorkloadDetail{}, err
	}

	switch normalizeKind(kind) {
	case "Deployment":
		item, err := bundle.Typed.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadDetail{}, err
		}
		return s.buildDetail(ctx, bundle, deploymentSummary(*item), item.Labels, item.Annotations, item.Spec.Strategy, item.Spec.Template.Spec.Containers, metav1.FormatLabelSelector(item.Spec.Selector))
	case "StatefulSet":
		item, err := bundle.Typed.AppsV1().StatefulSets(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadDetail{}, err
		}
		return s.buildDetail(ctx, bundle, statefulSetSummary(*item), item.Labels, item.Annotations, item.Spec.UpdateStrategy, item.Spec.Template.Spec.Containers, metav1.FormatLabelSelector(item.Spec.Selector))
	case "DaemonSet":
		item, err := bundle.Typed.AppsV1().DaemonSets(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadDetail{}, err
		}
		return s.buildDetail(ctx, bundle, daemonSetSummary(*item), item.Labels, item.Annotations, item.Spec.UpdateStrategy, item.Spec.Template.Spec.Containers, metav1.FormatLabelSelector(&metav1.LabelSelector{MatchLabels: item.Spec.Template.Labels}))
	case "Job":
		item, err := bundle.Typed.BatchV1().Jobs(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadDetail{}, err
		}
		return s.buildDetail(ctx, bundle, jobSummary(*item), item.Labels, item.Annotations, nil, item.Spec.Template.Spec.Containers, metav1.FormatLabelSelector(item.Spec.Selector))
	case "CronJob":
		item, err := bundle.Typed.BatchV1().CronJobs(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadDetail{}, err
		}
		return s.buildDetail(ctx, bundle, cronJobSummary(*item), item.Labels, item.Annotations, nil, item.Spec.JobTemplate.Spec.Template.Spec.Containers, metav1.FormatLabelSelector(item.Spec.JobTemplate.Spec.Selector))
	default:
		return WorkloadDetail{}, fmt.Errorf("unsupported workload kind %q", kind)
	}
}

func (s *Service) Scale(ctx context.Context, clusterID, namespace, kind, name string, replicas int32) (WorkloadSummary, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return WorkloadSummary{}, err
	}

	scale := &autoscalingv1.Scale{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec: autoscalingv1.ScaleSpec{
			Replicas: replicas,
		},
	}
	switch normalizeKind(kind) {
	case "Deployment":
		if _, err := bundle.Typed.AppsV1().Deployments(namespace).UpdateScale(ctx, name, scale, metav1.UpdateOptions{}); err != nil {
			return WorkloadSummary{}, err
		}
		item, err := bundle.Typed.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		return deploymentSummary(*item), nil
	case "StatefulSet":
		if _, err := bundle.Typed.AppsV1().StatefulSets(namespace).UpdateScale(ctx, name, scale, metav1.UpdateOptions{}); err != nil {
			return WorkloadSummary{}, err
		}
		item, err := bundle.Typed.AppsV1().StatefulSets(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		return statefulSetSummary(*item), nil
	default:
		return WorkloadSummary{}, fmt.Errorf("scale only supports Deployment and StatefulSet")
	}
}

func (s *Service) Restart(ctx context.Context, clusterID, namespace, kind, name string) (WorkloadSummary, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return WorkloadSummary{}, err
	}
	restartedAt := time.Now().UTC().Format(time.RFC3339)

	switch normalizeKind(kind) {
	case "Deployment":
		item, err := bundle.Typed.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		restartTemplate(&item.Spec.Template.ObjectMeta, restartedAt)
		updated, err := bundle.Typed.AppsV1().Deployments(namespace).Update(ctx, item, metav1.UpdateOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		return deploymentSummary(*updated), nil
	case "StatefulSet":
		item, err := bundle.Typed.AppsV1().StatefulSets(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		restartTemplate(&item.Spec.Template.ObjectMeta, restartedAt)
		updated, err := bundle.Typed.AppsV1().StatefulSets(namespace).Update(ctx, item, metav1.UpdateOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		return statefulSetSummary(*updated), nil
	case "DaemonSet":
		item, err := bundle.Typed.AppsV1().DaemonSets(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		restartTemplate(&item.Spec.Template.ObjectMeta, restartedAt)
		updated, err := bundle.Typed.AppsV1().DaemonSets(namespace).Update(ctx, item, metav1.UpdateOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		return daemonSetSummary(*updated), nil
	case "Job":
		item, err := bundle.Typed.BatchV1().Jobs(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		restartTemplate(&item.Spec.Template.ObjectMeta, restartedAt)
		updated, err := bundle.Typed.BatchV1().Jobs(namespace).Update(ctx, item, metav1.UpdateOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		return jobSummary(*updated), nil
	case "CronJob":
		item, err := bundle.Typed.BatchV1().CronJobs(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		restartTemplate(&item.Spec.JobTemplate.Spec.Template.ObjectMeta, restartedAt)
		updated, err := bundle.Typed.BatchV1().CronJobs(namespace).Update(ctx, item, metav1.UpdateOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		return cronJobSummary(*updated), nil
	default:
		return WorkloadSummary{}, fmt.Errorf("unsupported workload kind %q", kind)
	}
}

func (s *Service) Rollback(ctx context.Context, clusterID, namespace, kind, name string) (WorkloadSummary, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return WorkloadSummary{}, err
	}

	switch normalizeKind(kind) {
	case "Deployment":
		item, err := bundle.Typed.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		previous, err := previousReplicaSet(ctx, bundle, namespace, item)
		if err != nil {
			return WorkloadSummary{}, err
		}
		item.Spec.Template = previous.Spec.Template
		updated, err := bundle.Typed.AppsV1().Deployments(namespace).Update(ctx, item, metav1.UpdateOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		return deploymentSummary(*updated), nil
	case "StatefulSet":
		item, err := bundle.Typed.AppsV1().StatefulSets(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		template, err := previousStatefulSetTemplate(ctx, bundle, namespace, item)
		if err != nil {
			return WorkloadSummary{}, err
		}
		item.Spec.Template = template
		updated, err := bundle.Typed.AppsV1().StatefulSets(namespace).Update(ctx, item, metav1.UpdateOptions{})
		if err != nil {
			return WorkloadSummary{}, err
		}
		return statefulSetSummary(*updated), nil
	default:
		return WorkloadSummary{}, fmt.Errorf("rollback only supports Deployment and StatefulSet")
	}
}

func (s *Service) Delete(ctx context.Context, clusterID, namespace, kind, name string) error {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return err
	}

	switch normalizeKind(kind) {
	case "Deployment":
		return bundle.Typed.AppsV1().Deployments(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	case "StatefulSet":
		return bundle.Typed.AppsV1().StatefulSets(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	case "DaemonSet":
		return bundle.Typed.AppsV1().DaemonSets(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	case "Job":
		return bundle.Typed.BatchV1().Jobs(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	case "CronJob":
		return bundle.Typed.BatchV1().CronJobs(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	default:
		return fmt.Errorf("unsupported workload kind %q", kind)
	}
}

func (s *Service) ExportYAML(ctx context.Context, clusterID, namespace, kind, name string) (string, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return "", err
	}

	resource, err := getResource(ctx, bundle, namespace, kind, name)
	if err != nil {
		return "", err
	}
	sanitize(resource)

	var buffer bytes.Buffer
	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)
	if err := encoder.Encode(resource.Object); err != nil {
		return "", fmt.Errorf("encode workload yaml: %w", err)
	}
	return buffer.String(), nil
}

func (s *Service) UpdateYAML(ctx context.Context, clusterID, namespace string, content []byte) (WorkloadSummary, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return WorkloadSummary{}, err
	}

	var object map[string]any
	if err := yaml.Unmarshal(content, &object); err != nil {
		return WorkloadSummary{}, fmt.Errorf("parse workload yaml: %w", err)
	}
	resource := &unstructured.Unstructured{Object: object}
	gvk := resource.GroupVersionKind()
	if gvk.Kind == "" {
		return WorkloadSummary{}, fmt.Errorf("workload yaml requires apiVersion and kind")
	}
	mapping, err := resolveMapping(bundle, gvk)
	if err != nil {
		return WorkloadSummary{}, err
	}
	if resource.GetNamespace() == "" {
		resource.SetNamespace(namespace)
	}
	updated, err := bundle.Dynamic.Resource(mapping.Resource).Namespace(resource.GetNamespace()).Update(ctx, resource, metav1.UpdateOptions{})
	if err != nil {
		return WorkloadSummary{}, err
	}
	return summaryFromUnstructured(updated)
}

func (s *Service) buildDetail(
	ctx context.Context,
	bundle *clients.Bundle,
	summary WorkloadSummary,
	labels map[string]string,
	annotations map[string]string,
	strategy any,
	containers []corev1.Container,
	selector string,
) (WorkloadDetail, error) {
	pods, err := listPods(ctx, bundle, summary.Namespace, selector)
	if err != nil {
		return WorkloadDetail{}, err
	}
	events, err := listEvents(ctx, bundle, summary.Namespace, summary.Kind, summary.Name)
	if err != nil {
		return WorkloadDetail{}, err
	}
	return WorkloadDetail{
		Summary:     summary,
		Labels:      labels,
		Annotations: annotations,
		Strategy:    strategy,
		Containers:  summarizeContainers(containers),
		Pods:        pods,
		Events:      events,
	}, nil
}

func (s *PodService) Get(ctx context.Context, clusterID, namespace, podName string) (PodDetail, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return PodDetail{}, err
	}
	item, err := bundle.Typed.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return PodDetail{}, err
	}
	events, err := s.Events(ctx, clusterID, namespace, podName)
	if err != nil {
		return PodDetail{}, err
	}
	return PodDetail{
		Name:       item.Name,
		Namespace:  item.Namespace,
		Status:     string(item.Status.Phase),
		NodeName:   item.Spec.NodeName,
		PodIP:      item.Status.PodIP,
		Labels:     item.Labels,
		CreatedAt:  item.CreationTimestamp.Time.UTC(),
		Containers: summarizeContainers(item.Spec.Containers),
		Events:     events,
	}, nil
}

func (s *PodService) Events(ctx context.Context, clusterID, namespace, podName string) ([]EventSummary, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	return listEvents(ctx, bundle, namespace, "Pod", podName)
}

func (s *PodService) OpenLogStream(ctx context.Context, clusterID, namespace, podName, container string, tailLines, sinceSeconds *int64) (io.ReadCloser, error) {
	bundle, err := s.resolver.Resolve(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	return podlogs.Open(ctx, bundle, namespace, podName, podlogs.StreamOptions{
		Container:    container,
		Follow:       true,
		TailLines:    tailLines,
		SinceSeconds: sinceSeconds,
	})
}

func StreamLogLines(reader io.Reader, onLine func(string) error) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		if err := onLine(scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func IsNotFound(err error) bool {
	return apierrors.IsNotFound(err)
}

func listPods(ctx context.Context, bundle *clients.Bundle, namespace, selector string) ([]PodSummary, error) {
	list, err := bundle.Typed.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{LabelSelector: selector})
	if err != nil {
		return nil, fmt.Errorf("list workload pods: %w", err)
	}
	items := make([]PodSummary, 0, len(list.Items))
	for _, item := range list.Items {
		items = append(items, PodSummary{
			Name:      item.Name,
			Status:    string(item.Status.Phase),
			NodeName:  item.Spec.NodeName,
			PodIP:     item.Status.PodIP,
			CreatedAt: item.CreationTimestamp.Time.UTC(),
		})
	}
	return items, nil
}

func listEvents(ctx context.Context, bundle *clients.Bundle, namespace, kind, name string) ([]EventSummary, error) {
	list, err := bundle.Typed.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("involvedObject.kind=%s,involvedObject.name=%s", kind, name),
	})
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	items := make([]EventSummary, 0, len(list.Items))
	for _, item := range list.Items {
		timestamp := item.LastTimestamp.Time.UTC()
		if timestamp.IsZero() {
			timestamp = item.EventTime.Time.UTC()
		}
		items = append(items, EventSummary{
			Type:      item.Type,
			Reason:    item.Reason,
			Message:   item.Message,
			Count:     item.Count,
			Timestamp: timestamp,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Timestamp.After(items[j].Timestamp) })
	return items, nil
}

func getResource(ctx context.Context, bundle *clients.Bundle, namespace, kind, name string) (*unstructured.Unstructured, error) {
	gvk := clients.PreferredGVK(normalizeKind(kind))
	if gvk.Kind == "" {
		return nil, fmt.Errorf("unsupported workload kind %q", kind)
	}
	mapping, err := resolveMapping(bundle, gvk)
	if err != nil {
		return nil, err
	}
	return bundle.Dynamic.Resource(mapping.Resource).Namespace(namespace).Get(ctx, name, metav1.GetOptions{})
}

func resolveMapping(bundle *clients.Bundle, gvk schema.GroupVersionKind) (*meta.RESTMapping, error) {
	groupResources, err := restmapper.GetAPIGroupResources(bundle.Discovery)
	if err != nil {
		return nil, fmt.Errorf("build rest mapper: %w", err)
	}
	mapper := restmapper.NewDiscoveryRESTMapper(groupResources)
	mapping, err := mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
	if err != nil {
		return nil, fmt.Errorf("resolve %s mapping: %w", gvk.String(), err)
	}
	return mapping, nil
}

func sanitize(resource *unstructured.Unstructured) {
	unstructured.RemoveNestedField(resource.Object, "metadata", "uid")
	unstructured.RemoveNestedField(resource.Object, "metadata", "resourceVersion")
	unstructured.RemoveNestedField(resource.Object, "metadata", "creationTimestamp")
	unstructured.RemoveNestedField(resource.Object, "metadata", "generation")
	unstructured.RemoveNestedField(resource.Object, "metadata", "managedFields")
	unstructured.RemoveNestedField(resource.Object, "status")
}

func summaryFromUnstructured(resource *unstructured.Unstructured) (WorkloadSummary, error) {
	switch resource.GetKind() {
	case "Deployment":
		var item appsv1.Deployment
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(resource.Object, &item); err != nil {
			return WorkloadSummary{}, err
		}
		return deploymentSummary(item), nil
	case "StatefulSet":
		var item appsv1.StatefulSet
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(resource.Object, &item); err != nil {
			return WorkloadSummary{}, err
		}
		return statefulSetSummary(item), nil
	case "DaemonSet":
		var item appsv1.DaemonSet
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(resource.Object, &item); err != nil {
			return WorkloadSummary{}, err
		}
		return daemonSetSummary(item), nil
	case "Job":
		var item batchv1.Job
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(resource.Object, &item); err != nil {
			return WorkloadSummary{}, err
		}
		return jobSummary(item), nil
	case "CronJob":
		var item batchv1.CronJob
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(resource.Object, &item); err != nil {
			return WorkloadSummary{}, err
		}
		return cronJobSummary(item), nil
	default:
		return WorkloadSummary{}, fmt.Errorf("unsupported workload kind %q", resource.GetKind())
	}
}

func previousReplicaSet(ctx context.Context, bundle *clients.Bundle, namespace string, deployment *appsv1.Deployment) (*appsv1.ReplicaSet, error) {
	list, err := bundle.Typed.AppsV1().ReplicaSets(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: metav1.FormatLabelSelector(deployment.Spec.Selector),
	})
	if err != nil {
		return nil, fmt.Errorf("list deployment revisions: %w", err)
	}

	revisions := make([]appsv1.ReplicaSet, 0)
	for _, item := range list.Items {
		if metav1.IsControlledBy(&item, deployment) {
			revisions = append(revisions, item)
		}
	}
	if len(revisions) < 2 {
		return nil, fmt.Errorf("no previous deployment revision available")
	}
	sort.Slice(revisions, func(i, j int) bool {
		return deploymentRevision(revisions[i]) > deploymentRevision(revisions[j])
	})
	return &revisions[1], nil
}

func previousStatefulSetTemplate(ctx context.Context, bundle *clients.Bundle, namespace string, statefulSet *appsv1.StatefulSet) (corev1.PodTemplateSpec, error) {
	list, err := bundle.Typed.AppsV1().ControllerRevisions(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return corev1.PodTemplateSpec{}, fmt.Errorf("list statefulset revisions: %w", err)
	}
	type revisionTemplate struct {
		Revision int64
		Template corev1.PodTemplateSpec
	}
	var templates []revisionTemplate
	for _, item := range list.Items {
		if !metav1.IsControlledBy(&item, statefulSet) {
			continue
		}
		var payload struct {
			Spec struct {
				Template corev1.PodTemplateSpec `json:"template"`
			} `json:"spec"`
		}
		if err := json.Unmarshal(item.Data.Raw, &payload); err != nil {
			continue
		}
		templates = append(templates, revisionTemplate{
			Revision: item.Revision,
			Template: payload.Spec.Template,
		})
	}
	if len(templates) < 2 {
		return corev1.PodTemplateSpec{}, fmt.Errorf("no previous statefulset revision available")
	}
	sort.Slice(templates, func(i, j int) bool { return templates[i].Revision > templates[j].Revision })
	return templates[1].Template, nil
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
		return strings.ToLower(status) != "healthy" && strings.ToLower(status) != "running" && strings.ToLower(status) != "completed" && strings.ToLower(status) != "scheduled"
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
