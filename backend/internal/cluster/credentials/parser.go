package credentials

import (
	"encoding/json"
	"fmt"
	"net/url"

	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

type TokenInput struct {
	APIServer     string `json:"apiServer"`
	Token         string `json:"token"`
	CABundle      string `json:"caBundle,omitempty"`
	SkipTLSVerify bool   `json:"skipTlsVerify,omitempty"`
}

func ParseKubeconfigContexts(content string, contexts []string) ([]byte, string, error) {
	cfg, err := clientcmd.Load([]byte(content))
	if err != nil {
		return nil, "", fmt.Errorf("parse kubeconfig: %w", err)
	}
	if len(contexts) == 0 {
		contexts = []string{cfg.CurrentContext}
	}
	filtered := clientcmdapi.NewConfig()
	for _, ctxName := range contexts {
		ctx, ok := cfg.Contexts[ctxName]
		if !ok {
			return nil, "", fmt.Errorf("context %q not found in kubeconfig", ctxName)
		}
		filtered.Contexts[ctxName] = ctx
		if cluster, ok := cfg.Clusters[ctx.Cluster]; ok {
			filtered.Clusters[ctx.Cluster] = cluster
		}
		if auth, ok := cfg.AuthInfos[ctx.AuthInfo]; ok {
			filtered.AuthInfos[ctx.AuthInfo] = auth
		}
	}
	filtered.CurrentContext = contexts[0]
	bytes, err := clientcmd.Write(*filtered)
	if err != nil {
		return nil, "", fmt.Errorf("serialize kubeconfig: %w", err)
	}
	server := ""
	if ctx, ok := filtered.Contexts[filtered.CurrentContext]; ok {
		if cluster, ok := filtered.Clusters[ctx.Cluster]; ok {
			server = cluster.Server
		}
	}
	return bytes, server, nil
}

func ParseTokenInput(input TokenInput) ([]byte, string, error) {
	if input.Token == "" {
		return nil, "", fmt.Errorf("token is required")
	}
	if _, err := url.ParseRequestURI(input.APIServer); err != nil {
		return nil, "", fmt.Errorf("invalid api server: %w", err)
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return nil, "", fmt.Errorf("marshal token payload: %w", err)
	}
	return payload, input.APIServer, nil
}
