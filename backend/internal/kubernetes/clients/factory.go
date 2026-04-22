package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/credentials"
	"k8s.io/apimachinery/pkg/runtime/schema"
	versioninfo "k8s.io/apimachinery/pkg/version"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Bundle struct {
	REST      *rest.Config
	Typed     kubernetes.Interface
	Dynamic   dynamic.Interface
	Discovery discovery.DiscoveryInterface

	versionOnce sync.Once
	versionInfo *versioninfo.Info
	versionErr  error
}

func FromCredential(ctx context.Context, credentialType string, payload []byte) (*Bundle, error) {
	cfg, err := restConfigFromPayload(credentialType, payload)
	if err != nil {
		return nil, err
	}
	cfg = rest.CopyConfig(cfg)
	cfg.Timeout = 15 * time.Second

	typed, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("create typed client: %w", err)
	}
	dyn, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("create dynamic client: %w", err)
	}
	disco, err := discovery.NewDiscoveryClientForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("create discovery client: %w", err)
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	return &Bundle{
		REST:      cfg,
		Typed:     typed,
		Dynamic:   dyn,
		Discovery: disco,
	}, nil
}

func restConfigFromPayload(credentialType string, payload []byte) (*rest.Config, error) {
	switch credentialType {
	case "kubeconfig":
		return clientcmd.RESTConfigFromKubeConfig(payload)
	case "token":
		var input credentials.TokenInput
		if err := json.Unmarshal(payload, &input); err != nil {
			return nil, fmt.Errorf("decode token payload: %w", err)
		}
		return &rest.Config{
			Host:        input.APIServer,
			BearerToken: input.Token,
			TLSClientConfig: rest.TLSClientConfig{
				CAData:   []byte(input.CABundle),
				Insecure: input.SkipTLSVerify,
			},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported credential type %q", credentialType)
	}
}

func PreferredGVK(kind string) schema.GroupVersionKind {
	switch kind {
	case "Deployment":
		return schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}
	case "StatefulSet":
		return schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "StatefulSet"}
	case "DaemonSet":
		return schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "DaemonSet"}
	case "Job":
		return schema.GroupVersionKind{Group: "batch", Version: "v1", Kind: "Job"}
	case "CronJob":
		return schema.GroupVersionKind{Group: "batch", Version: "v1", Kind: "CronJob"}
	default:
		return schema.GroupVersionKind{}
	}
}

func (b *Bundle) ServerVersion() (*versioninfo.Info, error) {
	b.versionOnce.Do(func() {
		b.versionInfo, b.versionErr = b.Discovery.ServerVersion()
	})
	return b.versionInfo, b.versionErr
}
