package workloads

import (
	"context"
	"fmt"
	"sort"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
)

func (s *Service) List(ctx context.Context, clusterID, namespace, kind, status string) ([]WorkloadSummary, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "list workloads")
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
	bundle, err := s.resolveCompatible(ctx, clusterID, "get workload")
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
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].Name < items[j].Name
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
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
		if timestamp.IsZero() {
			timestamp = item.FirstTimestamp.Time.UTC()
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
