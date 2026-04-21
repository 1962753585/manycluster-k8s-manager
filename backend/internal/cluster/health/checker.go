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

func Check(ctx context.Context, bundle *clients.Bundle) (Summary, map[string]bool, error) {
	serverVersion, err := bundle.Discovery.ServerVersion()
	if err != nil {
		return Summary{}, nil, fmt.Errorf("read server version: %w", err)
	}
	nodes, err := bundle.Typed.CoreV1().Nodes().List(ctx, metav1.ListOptions{Limit: 500})
	if err != nil {
		return Summary{}, nil, fmt.Errorf("list nodes: %w", err)
	}
	namespaces, err := bundle.Typed.CoreV1().Namespaces().List(ctx, metav1.ListOptions{Limit: 1000})
	if err != nil {
		return Summary{}, nil, fmt.Errorf("list namespaces: %w", err)
	}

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

	capabilities := map[string]bool{
		"clusterList":      subjectAccess(ctx, bundle, "", "", "list", "namespaces"),
		"namespaceCreate":  subjectAccess(ctx, bundle, "", "", "create", "namespaces"),
		"workloadUpdate":   subjectAccess(ctx, bundle, "apps", "*", "update", "deployments"),
		"workloadDelete":   subjectAccess(ctx, bundle, "apps", "*", "delete", "deployments"),
		"yamlApply":        subjectAccess(ctx, bundle, "", "*", "create", "configmaps"),
		"resourceRead":     subjectAccess(ctx, bundle, "", "*", "list", "pods"),
		"logStreamRead":    subjectAccess(ctx, bundle, "", "*", "get", "pods/log"),
		"serviceManage":    subjectAccess(ctx, bundle, "", "*", "list", "services"),
		"configMapManage":  subjectAccess(ctx, bundle, "", "*", "list", "configmaps"),
		"secretManage":     subjectAccess(ctx, bundle, "", "*", "list", "secrets"),
		"persistentClaims": subjectAccess(ctx, bundle, "", "*", "list", "persistentvolumeclaims"),
	}

	return Summary{
		Version:        serverVersion.GitVersion,
		NodeCount:      len(nodes.Items),
		NamespaceCount: len(namespaces.Items),
		ResourceCounts: resourceCounts,
	}, capabilities, nil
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

func TimeoutContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, 15*time.Second)
}
