package yamlapply

import (
	"context"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/restmapper"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
)

var exportKinds = map[string]schema.GroupVersionKind{
	"configmap":             {Group: "", Version: "v1", Kind: "ConfigMap"},
	"secret":                {Group: "", Version: "v1", Kind: "Secret"},
	"service":               {Group: "", Version: "v1", Kind: "Service"},
	"persistentvolumeclaim": {Group: "", Version: "v1", Kind: "PersistentVolumeClaim"},
	"pvc":                   {Group: "", Version: "v1", Kind: "PersistentVolumeClaim"},
	"namespace":             {Group: "", Version: "v1", Kind: "Namespace"},
	"deployment":            {Group: "apps", Version: "v1", Kind: "Deployment"},
	"statefulset":           {Group: "apps", Version: "v1", Kind: "StatefulSet"},
	"daemonset":             {Group: "apps", Version: "v1", Kind: "DaemonSet"},
	"job":                   {Group: "batch", Version: "v1", Kind: "Job"},
	"cronjob":               {Group: "batch", Version: "v1", Kind: "CronJob"},
}

func Export(ctx context.Context, bundle *clients.Bundle, namespace, kind, name string) (*unstructured.Unstructured, error) {
	gvk, err := resolveExportGVK(kind)
	if err != nil {
		return nil, err
	}

	mapper := restmapper.NewDeferredDiscoveryRESTMapper(memory.NewMemCacheClient(bundle.Discovery))
	mapping, err := mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
	if err != nil {
		return nil, fmt.Errorf("resolve rest mapping for %s: %w", gvk.String(), err)
	}

	resource := dynamicResource(bundle, mapping, namespace)
	item, err := resource.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	sanitize(item, mapping.Scope.Name())
	return item, nil
}

func resolveExportGVK(kind string) (schema.GroupVersionKind, error) {
	if gvk := clients.PreferredGVK(kind); !gvk.Empty() {
		return gvk, nil
	}

	normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(kind), " ", ""))
	if gvk, ok := exportKinds[normalized]; ok {
		return gvk, nil
	}
	return schema.GroupVersionKind{}, fmt.Errorf("unsupported export kind %q", kind)
}

func sanitize(item *unstructured.Unstructured, scope meta.RESTScopeName) {
	unstructured.RemoveNestedField(item.Object, "metadata", "uid")
	unstructured.RemoveNestedField(item.Object, "metadata", "resourceVersion")
	unstructured.RemoveNestedField(item.Object, "metadata", "generation")
	unstructured.RemoveNestedField(item.Object, "metadata", "creationTimestamp")
	unstructured.RemoveNestedField(item.Object, "metadata", "managedFields")
	unstructured.RemoveNestedField(item.Object, "metadata", "selfLink")
	unstructured.RemoveNestedField(item.Object, "metadata", "ownerReferences")
	unstructured.RemoveNestedField(item.Object, "metadata", "finalizers")
	unstructured.RemoveNestedField(item.Object, "status")

	if scope == meta.RESTScopeNameRoot {
		unstructured.RemoveNestedField(item.Object, "metadata", "namespace")
	}

	cleanAnnotations(item)
	cleanSpec(item)
}

func cleanAnnotations(item *unstructured.Unstructured) {
	annotations, found, err := unstructured.NestedStringMap(item.Object, "metadata", "annotations")
	if err != nil || !found {
		return
	}

	for key := range annotations {
		switch {
		case strings.HasPrefix(key, "kubectl.kubernetes.io/"):
			delete(annotations, key)
		case strings.HasPrefix(key, "control-plane.alpha.kubernetes.io/"):
			delete(annotations, key)
		case strings.HasPrefix(key, "pv.kubernetes.io/"):
			delete(annotations, key)
		case strings.HasPrefix(key, "volume.kubernetes.io/"):
			delete(annotations, key)
		case key == "deployment.kubernetes.io/revision":
			delete(annotations, key)
		case key == "kubernetes.io/service-account.uid":
			delete(annotations, key)
		}
	}

	if len(annotations) == 0 {
		unstructured.RemoveNestedField(item.Object, "metadata", "annotations")
		return
	}
	_ = unstructured.SetNestedStringMap(item.Object, annotations, "metadata", "annotations")
}

func cleanSpec(item *unstructured.Unstructured) {
	switch strings.ToLower(item.GetKind()) {
	case "service":
		unstructured.RemoveNestedField(item.Object, "spec", "clusterIP")
		unstructured.RemoveNestedField(item.Object, "spec", "clusterIPs")
		unstructured.RemoveNestedField(item.Object, "spec", "healthCheckNodePort")
	case "persistentvolumeclaim":
		unstructured.RemoveNestedField(item.Object, "spec", "volumeName")
	case "namespace":
		unstructured.RemoveNestedField(item.Object, "spec", "finalizers")
	}
}
