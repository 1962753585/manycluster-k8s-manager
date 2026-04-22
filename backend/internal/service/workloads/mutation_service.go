package workloads

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"gopkg.in/yaml.v3"
	appsv1 "k8s.io/api/apps/v1"
	autoscalingv1 "k8s.io/api/autoscaling/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/restmapper"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
)

func (s *Service) Scale(ctx context.Context, clusterID, namespace, kind, name string, replicas int32) (WorkloadSummary, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "scale workload")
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
	bundle, err := s.resolveCompatible(ctx, clusterID, "restart workload")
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
	bundle, err := s.resolveCompatible(ctx, clusterID, "rollback workload")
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
	bundle, err := s.resolveCompatible(ctx, clusterID, "delete workload")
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
	bundle, err := s.resolveCompatible(ctx, clusterID, "export workload yaml")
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
	bundle, err := s.resolveCompatible(ctx, clusterID, "update workload yaml")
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
