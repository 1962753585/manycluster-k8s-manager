package health

import (
	"context"
	"fmt"
	"time"

	authv1 "k8s.io/api/authorization/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
)

type Summary struct {
	Version        string         `json:"version"`
	NodeCount      int            `json:"nodeCount"`
	NamespaceCount int            `json:"namespaceCount"`
	ResourceCounts map[string]int `json:"resourceCounts"`
}

type Report struct {
	Summary      Summary         `json:"summary"`
	Capabilities map[string]bool `json:"capabilities"`
}

func Check(ctx context.Context, bundle *clients.Bundle) (Summary, map[string]bool, error) {
	report, err := Inspect(ctx, bundle)
	if err != nil {
		return Summary{}, nil, err
	}
	return report.Summary, report.Capabilities, nil
}

func Inspect(ctx context.Context, bundle *clients.Bundle) (Report, error) {
	return InspectWithChecks(ctx, bundle, DefaultCapabilityChecks())
}

func InspectWithChecks(ctx context.Context, bundle *clients.Bundle, checks []CapabilityCheck) (Report, error) {
	serverVersion, err := bundle.Discovery.ServerVersion()
	if err != nil {
		return Report{}, fmt.Errorf("read server version: %w", err)
	}
	nodes, err := bundle.Typed.CoreV1().Nodes().List(ctx, metav1.ListOptions{Limit: 500})
	if err != nil {
		return Report{}, fmt.Errorf("list nodes: %w", err)
	}
	namespaces, err := bundle.Typed.CoreV1().Namespaces().List(ctx, metav1.ListOptions{Limit: 1000})
	if err != nil {
		return Report{}, fmt.Errorf("list namespaces: %w", err)
	}

	resourceCounts := collectResourceCounts(ctx, bundle)
	capabilities := collectCapabilities(ctx, bundle, checks)

	return Report{
		Summary: Summary{
			Version:        serverVersion.GitVersion,
			NodeCount:      len(nodes.Items),
			NamespaceCount: len(namespaces.Items),
			ResourceCounts: resourceCounts,
		},
		Capabilities: capabilities,
	}, nil
}

func subjectAccess(ctx context.Context, bundle *clients.Bundle, group, namespace, verb, resource string) bool {
	review, err := bundle.Typed.AuthorizationV1().SelfSubjectAccessReviews().Create(ctx, &authv1.SelfSubjectAccessReview{
		Spec: authv1.SelfSubjectAccessReviewSpec{
			ResourceAttributes: &authv1.ResourceAttributes{
				Group:     group,
				Namespace: namespace,
				Verb:      verb,
				Resource:  resource,
			},
		},
	}, metav1.CreateOptions{})
	if err != nil {
		return false
	}
	return review.Status.Allowed
}

func collectCapabilities(ctx context.Context, bundle *clients.Bundle, checks []CapabilityCheck) map[string]bool {
	capabilities := make(map[string]bool, len(checks))
	for _, check := range checks {
		capabilities[check.Key] = subjectAccess(ctx, bundle, check.Group, check.Namespace, check.Verb, check.Resource)
	}
	return capabilities
}

func collectResourceCounts(ctx context.Context, bundle *clients.Bundle) map[string]int {
	resourceCounts := map[string]int{}

	if pods, err := bundle.Typed.CoreV1().Pods("").List(ctx, metav1.ListOptions{Limit: 1000}); err == nil {
		resourceCounts["pods"] = len(pods.Items)
	}
	if items, err := bundle.Typed.AppsV1().Deployments("").List(ctx, metav1.ListOptions{Limit: 1000}); err == nil {
		resourceCounts["deployments"] = len(items.Items)
	}
	if items, err := bundle.Typed.AppsV1().StatefulSets("").List(ctx, metav1.ListOptions{Limit: 1000}); err == nil {
		resourceCounts["statefulSets"] = len(items.Items)
	}
	if items, err := bundle.Typed.AppsV1().DaemonSets("").List(ctx, metav1.ListOptions{Limit: 1000}); err == nil {
		resourceCounts["daemonSets"] = len(items.Items)
	}
	if items, err := bundle.Typed.BatchV1().Jobs("").List(ctx, metav1.ListOptions{Limit: 1000}); err == nil {
		resourceCounts["jobs"] = len(items.Items)
	}
	if items, err := bundle.Typed.BatchV1().CronJobs("").List(ctx, metav1.ListOptions{Limit: 1000}); err == nil {
		resourceCounts["cronJobs"] = len(items.Items)
	}
	if items, err := bundle.Typed.CoreV1().Services("").List(ctx, metav1.ListOptions{Limit: 1000}); err == nil {
		resourceCounts["services"] = len(items.Items)
	}

	return resourceCounts
}

func TimeoutContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, 15*time.Second)
}
