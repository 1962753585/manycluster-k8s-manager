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

type ValidationResult struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
	Action    string `json:"action"`
	Validated bool   `json:"validated"`
	Warning   string `json:"warning,omitempty"`
}

type document struct {
	object   *unstructured.Unstructured
	resource dynamic.ResourceInterface
	action   string
}

func Apply(ctx context.Context, bundle *clients.Bundle, defaultNamespace string, content []byte) ([]Result, error) {
	documents, err := parseDocuments(ctx, bundle, defaultNamespace, content)
	if err != nil {
		return nil, err
	}
	if _, err := ValidateParsed(ctx, documents); err != nil {
		return nil, err
	}

	results := make([]Result, 0, len(documents))
	for _, doc := range documents {
		obj := doc.object.DeepCopy()
		if doc.action == "created" {
			if _, err := doc.resource.Create(ctx, obj, metav1.CreateOptions{}); err != nil {
				return nil, fmt.Errorf("create %s/%s: %w", obj.GroupVersionKind().Kind, displayName(obj), err)
			}
		} else {
			current, err := doc.resource.Get(ctx, obj.GetName(), metav1.GetOptions{})
			if err != nil {
				return nil, fmt.Errorf("get %s/%s: %w", obj.GroupVersionKind().Kind, displayName(obj), err)
			}
			obj.SetResourceVersion(current.GetResourceVersion())
			if _, err := doc.resource.Update(ctx, obj, metav1.UpdateOptions{}); err != nil {
				return nil, fmt.Errorf("update %s/%s: %w", obj.GroupVersionKind().Kind, displayName(obj), err)
			}
		}

		results = append(results, Result{
			Kind:      obj.GroupVersionKind().Kind,
			Name:      obj.GetName(),
			Namespace: obj.GetNamespace(),
			Action:    doc.action,
		})
	}
	return results, nil
}

func Validate(ctx context.Context, bundle *clients.Bundle, defaultNamespace string, content []byte) ([]ValidationResult, error) {
	documents, err := parseDocuments(ctx, bundle, defaultNamespace, content)
	if err != nil {
		return nil, err
	}
	return ValidateParsed(ctx, documents)
}

func ValidateParsed(ctx context.Context, documents []document) ([]ValidationResult, error) {
	results := make([]ValidationResult, 0, len(documents))
	for _, doc := range documents {
		obj := doc.object.DeepCopy()
		result := ValidationResult{
			Kind:      obj.GroupVersionKind().Kind,
			Name:      obj.GetName(),
			Namespace: obj.GetNamespace(),
			Action:    doc.action,
			Validated: true,
		}

		if doc.action == "created" {
			if _, err := doc.resource.Create(ctx, obj, metav1.CreateOptions{DryRun: []string{metav1.DryRunAll}}); err != nil {
				if warning, ok := dryRunWarning(err); ok {
					result.Validated = false
					result.Warning = warning
				} else {
					return nil, fmt.Errorf("validate create %s/%s: %w", obj.GroupVersionKind().Kind, displayName(obj), err)
				}
			}
		} else {
			current, err := doc.resource.Get(ctx, obj.GetName(), metav1.GetOptions{})
			if err != nil {
				return nil, fmt.Errorf("get %s/%s before validation: %w", obj.GroupVersionKind().Kind, displayName(obj), err)
			}
			obj.SetResourceVersion(current.GetResourceVersion())
			if _, err := doc.resource.Update(ctx, obj, metav1.UpdateOptions{DryRun: []string{metav1.DryRunAll}}); err != nil {
				if warning, ok := dryRunWarning(err); ok {
					result.Validated = false
					result.Warning = warning
				} else {
					return nil, fmt.Errorf("validate update %s/%s: %w", obj.GroupVersionKind().Kind, displayName(obj), err)
				}
			}
		}

		results = append(results, result)
	}
	return results, nil
}

func ParseKind(apiVersion, kind string) schema.GroupVersionKind {
	parts := strings.SplitN(apiVersion, "/", 2)
	if len(parts) == 1 {
		return schema.GroupVersionKind{Version: parts[0], Kind: kind}
	}
	return schema.GroupVersionKind{Group: parts[0], Version: parts[1], Kind: kind}
}

func parseDocuments(ctx context.Context, bundle *clients.Bundle, defaultNamespace string, content []byte) ([]document, error) {
	mapper := restmapper.NewDeferredDiscoveryRESTMapper(memory.NewMemCacheClient(bundle.Discovery))
	decoder := utilyaml.NewYAMLOrJSONDecoder(bytes.NewReader(content), 4096)
	documents := make([]document, 0)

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

		resource := dynamicResource(bundle, mapping, namespace)
		action, err := detectAction(ctx, resource, &obj)
		if err != nil {
			return nil, err
		}

		documents = append(documents, document{
			object:   obj.DeepCopy(),
			resource: resource,
			action:   action,
		})
	}

	if len(documents) == 0 {
		return nil, fmt.Errorf("yaml content did not contain any Kubernetes resources")
	}
	return documents, nil
}

func dynamicResource(bundle *clients.Bundle, mapping *meta.RESTMapping, namespace string) dynamic.ResourceInterface {
	if mapping.Scope.Name() == meta.RESTScopeNameRoot {
		return bundle.Dynamic.Resource(mapping.Resource)
	}
	return bundle.Dynamic.Resource(mapping.Resource).Namespace(namespace)
}

func detectAction(ctx context.Context, resource dynamic.ResourceInterface, obj *unstructured.Unstructured) (string, error) {
	name := obj.GetName()
	if name == "" {
		if strings.TrimSpace(obj.GetGenerateName()) == "" {
			return "", fmt.Errorf("%s is missing metadata.name", obj.GroupVersionKind().Kind)
		}
		return "created", nil
	}

	_, err := resource.Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return "created", nil
	}
	if err != nil {
		return "", fmt.Errorf("get %s/%s: %w", obj.GroupVersionKind().Kind, displayName(obj), err)
	}
	return "updated", nil
}

func displayName(obj *unstructured.Unstructured) string {
	if obj.GetName() != "" {
		return obj.GetName()
	}
	return obj.GetGenerateName()
}

func dryRunWarning(err error) (string, bool) {
	if apierrors.IsMethodNotSupported(err) || apierrors.IsServiceUnavailable(err) {
		return "server-side dry-run is not supported for this resource", true
	}
	if !strings.Contains(strings.ToLower(err.Error()), "dryrun") {
		return "", false
	}
	return "server-side dry-run is not supported for this resource", true
}
