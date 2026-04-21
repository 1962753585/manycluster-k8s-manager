package yamlapply

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/restmapper"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
)

type Result struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
	Action    string `json:"action"`
}

func Apply(ctx context.Context, bundle *clients.Bundle, defaultNamespace string, content []byte) ([]Result, error) {
	mapper := restmapper.NewDeferredDiscoveryRESTMapper(memory.NewMemCacheClient(bundle.Discovery))
	decoder := utilyaml.NewYAMLOrJSONDecoder(bytes.NewReader(content), 4096)
	results := []Result{}

	for {
		var obj unstructured.Unstructured
		if err := decoder.Decode(&obj); err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("decode yaml: %w", err)
		}
		if len(obj.Object) == 0 {
			continue
		}

		gvk := obj.GroupVersionKind()
		if gvk.Empty() {
			return nil, fmt.Errorf("yaml document missing apiVersion/kind")
		}
		mapping, err := mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
		if err != nil {
			return nil, fmt.Errorf("resolve rest mapping for %s: %w", gvk.String(), err)
		}

		namespace := obj.GetNamespace()
		if namespace == "" && mapping.Scope.Name() != meta.RESTScopeNameRoot {
			namespace = defaultNamespace
			obj.SetNamespace(namespace)
		}

		var resource dynamic.ResourceInterface
		if mapping.Scope.Name() != meta.RESTScopeNameRoot {
			resource = bundle.Dynamic.Resource(mapping.Resource).Namespace(namespace)
		} else {
			resource = bundle.Dynamic.Resource(mapping.Resource)
		}

		action := "created"
		current, err := resource.Get(ctx, obj.GetName(), metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			if _, err := resource.Create(ctx, &obj, metav1.CreateOptions{}); err != nil {
				return nil, fmt.Errorf("create %s/%s: %w", gvk.Kind, obj.GetName(), err)
			}
		} else if err != nil {
			return nil, fmt.Errorf("get %s/%s: %w", gvk.Kind, obj.GetName(), err)
		} else {
			action = "updated"
			obj.SetResourceVersion(current.GetResourceVersion())
			if _, err := resource.Update(ctx, &obj, metav1.UpdateOptions{}); err != nil {
				return nil, fmt.Errorf("update %s/%s: %w", gvk.Kind, obj.GetName(), err)
			}
		}

		results = append(results, Result{
			Kind:      gvk.Kind,
			Name:      obj.GetName(),
			Namespace: obj.GetNamespace(),
			Action:    action,
		})
	}

	return results, nil
}

func Export(ctx context.Context, bundle *clients.Bundle, namespace, kind, name string) (*unstructured.Unstructured, error) {
	gvk := clients.PreferredGVK(kind)
	if gvk.Empty() {
		return nil, fmt.Errorf("unsupported export kind %q", kind)
	}

	mapper := restmapper.NewDeferredDiscoveryRESTMapper(memory.NewMemCacheClient(bundle.Discovery))
	mapping, err := mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
	if err != nil {
		return nil, fmt.Errorf("resolve rest mapping for %s: %w", gvk.String(), err)
	}

	var resource dynamic.ResourceInterface
	if mapping.Scope.Name() != meta.RESTScopeNameRoot {
		resource = bundle.Dynamic.Resource(mapping.Resource).Namespace(namespace)
	} else {
		resource = bundle.Dynamic.Resource(mapping.Resource)
	}

	item, err := resource.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	sanitize(item)
	return item, nil
}

func sanitize(item *unstructured.Unstructured) {
	unstructured.RemoveNestedField(item.Object, "metadata", "uid")
	unstructured.RemoveNestedField(item.Object, "metadata", "resourceVersion")
	unstructured.RemoveNestedField(item.Object, "metadata", "generation")
	unstructured.RemoveNestedField(item.Object, "metadata", "creationTimestamp")
	unstructured.RemoveNestedField(item.Object, "metadata", "managedFields")
	unstructured.RemoveNestedField(item.Object, "metadata", "selfLink")
	unstructured.RemoveNestedField(item.Object, "status")

	annotations, found, err := unstructured.NestedStringMap(item.Object, "metadata", "annotations")
	if err == nil && found {
		for key := range annotations {
			if strings.HasPrefix(key, "kubectl.kubernetes.io/") {
				delete(annotations, key)
			}
		}
		if len(annotations) == 0 {
			unstructured.RemoveNestedField(item.Object, "metadata", "annotations")
		} else {
			_ = unstructured.SetNestedStringMap(item.Object, annotations, "metadata", "annotations")
		}
	}
}

func ParseKind(apiVersion, kind string) schema.GroupVersionKind {
	parts := strings.SplitN(apiVersion, "/", 2)
	if len(parts) == 1 {
		return schema.GroupVersionKind{Version: parts[0], Kind: kind}
	}
	return schema.GroupVersionKind{Group: parts[0], Version: parts[1], Kind: kind}
}
