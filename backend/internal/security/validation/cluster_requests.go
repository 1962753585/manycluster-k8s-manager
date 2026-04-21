package validation

import (
	"fmt"
	"net/url"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/credentials"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/models"
)

type ClusterCreateRequest struct {
	Mode              string         `json:"mode" binding:"required"`
	KubeconfigContent string         `json:"kubeconfigContent,omitempty"`
	Contexts          []string       `json:"contexts,omitempty"`
	APIServer         string         `json:"apiServer,omitempty"`
	Token             string         `json:"token,omitempty"`
	CABundle          string         `json:"caBundle,omitempty"`
	SkipTLSVerify     bool           `json:"skipTlsVerify,omitempty"`
	DisplayName       string         `json:"displayName" binding:"required"`
	Labels            []models.Label `json:"labels,omitempty"`
	Remark            string         `json:"remark,omitempty"`
}

type ClusterUpdateRequest struct {
	DisplayName string         `json:"displayName" binding:"required"`
	Labels      []models.Label `json:"labels,omitempty"`
	Remark      string         `json:"remark,omitempty"`
}

func (r ClusterCreateRequest) Validate() error {
	switch r.Mode {
	case "kubeconfig":
		if r.KubeconfigContent == "" {
			return fmt.Errorf("kubeconfigContent is required")
		}
	case "token":
		if _, err := url.ParseRequestURI(r.APIServer); err != nil {
			return fmt.Errorf("invalid apiServer: %w", err)
		}
		if r.Token == "" {
			return fmt.Errorf("token is required")
		}
	default:
		return fmt.Errorf("unsupported mode %q", r.Mode)
	}
	if r.DisplayName == "" {
		return fmt.Errorf("displayName is required")
	}
	return nil
}

func (r ClusterCreateRequest) TokenInput() credentials.TokenInput {
	return credentials.TokenInput{
		APIServer:     r.APIServer,
		Token:         r.Token,
		CABundle:      r.CABundle,
		SkipTLSVerify: r.SkipTLSVerify,
	}
}
