package clusters

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/credentials"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/health"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/versioning"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/models"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/security/validation"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/service/support"
)

func (s *Service) Create(ctx context.Context, req validation.ClusterCreateRequest) (models.Cluster, error) {
	if err := req.Validate(); err != nil {
		return models.Cluster{}, err
	}

	payload, apiServer, credentialType, err := prepareCredentialPayload(req)
	if err != nil {
		return models.Cluster{}, err
	}

	checkCtx, cancel := health.TimeoutContext(ctx)
	defer cancel()

	report, err := inspectCredential(checkCtx, credentialType, payload)
	if err != nil {
		support.AuditFailure("cluster.create.inspect", err,
			zap.String("displayName", req.DisplayName),
			zap.String("apiServer", apiServer),
		)
		return models.Cluster{}, err
	}

	assessment := versioning.Assess(report.Summary.Version)
	if !assessment.Supported {
		err = fmt.Errorf(assessment.Message)
		support.AuditFailure("cluster.create.compatibility_rejected", err,
			zap.String("displayName", req.DisplayName),
			zap.String("apiServer", apiServer),
			zap.String("version", report.Summary.Version),
		)
		return models.Cluster{}, err
	}

	cluster, credential, checkedAt, err := s.buildClusterRecord(req, apiServer, credentialType, payload, report)
	if err != nil {
		return models.Cluster{}, err
	}

	if err := s.repo.Create(ctx, cluster, credential); err != nil {
		support.AuditFailure("cluster.create.persist", err, zap.String("clusterId", cluster.ID))
		return models.Cluster{}, err
	}
	if err := s.repo.StoreSnapshot(ctx, cluster.ID, report.Summary.ResourceCounts, report.Capabilities, cluster, checkedAt); err != nil {
		support.AuditFailure("cluster.create.snapshot", err, zap.String("clusterId", cluster.ID))
		return models.Cluster{}, err
	}

	support.Audit("cluster.create",
		zap.String("clusterId", cluster.ID),
		zap.String("displayName", cluster.DisplayName),
		zap.String("apiServer", cluster.APIServer),
		zap.String("version", cluster.K8sVersion),
	)
	return cluster, nil
}

func (s *Service) Recheck(ctx context.Context, clusterID string) (models.Cluster, map[string]bool, error) {
	cluster, credential, err := s.repo.Get(ctx, clusterID)
	if err != nil {
		return models.Cluster{}, nil, err
	}

	plain, err := s.crypto.Decrypt(credential.EncryptedPayload, credential.Nonce)
	if err != nil {
		return models.Cluster{}, nil, fmt.Errorf("decrypt credential for recheck: %w", err)
	}

	checkCtx, cancel := health.TimeoutContext(ctx)
	defer cancel()

	report, err := inspectCredential(checkCtx, credential.CredentialType, plain)
	if err != nil {
		s.markClusterOffline(ctx, &cluster, err)
		support.AuditFailure("cluster.recheck.inspect", err, zap.String("clusterId", clusterID))
		return cluster, nil, err
	}

	assessment := versioning.Assess(report.Summary.Version)
	if !assessment.Supported {
		err = fmt.Errorf(assessment.Message)
		s.markClusterOffline(ctx, &cluster, err)
		support.AuditFailure("cluster.recheck.compatibility_rejected", err,
			zap.String("clusterId", clusterID),
			zap.String("version", report.Summary.Version),
		)
		return cluster, nil, err
	}

	checkedAt := time.Now().UTC()
	cluster.Status = "online"
	cluster.K8sVersion = report.Summary.Version
	cluster.NodeCount = report.Summary.NodeCount
	cluster.NamespaceCount = report.Summary.NamespaceCount
	cluster.LastCheckedAt = &checkedAt
	cluster.LastError = ""
	cluster.UpdatedAt = checkedAt

	if err := s.repo.UpdateMetadata(ctx, cluster); err != nil {
		support.AuditFailure("cluster.recheck.persist", err, zap.String("clusterId", clusterID))
		return models.Cluster{}, nil, err
	}
	if err := s.repo.StoreSnapshot(ctx, cluster.ID, report.Summary.ResourceCounts, report.Capabilities, cluster, checkedAt); err != nil {
		support.AuditFailure("cluster.recheck.snapshot", err, zap.String("clusterId", clusterID))
		return models.Cluster{}, nil, err
	}

	s.registry.Evict(clusterID)
	support.Audit("cluster.recheck",
		zap.String("clusterId", cluster.ID),
		zap.String("version", cluster.K8sVersion),
		zap.Bool("fallbackAware", assessment.NeedsFallback),
	)
	return cluster, report.Capabilities, nil
}

func prepareCredentialPayload(req validation.ClusterCreateRequest) ([]byte, string, string, error) {
	switch req.Mode {
	case "kubeconfig":
		payload, apiServer, err := credentials.ParseKubeconfigContexts(req.KubeconfigContent, req.Contexts)
		return payload, apiServer, "kubeconfig", err
	case "token":
		payload, apiServer, err := credentials.ParseTokenInput(req.TokenInput())
		return payload, apiServer, "token", err
	default:
		return nil, "", "", fmt.Errorf("unsupported mode %q", req.Mode)
	}
}

func (s *Service) buildClusterRecord(
	req validation.ClusterCreateRequest,
	apiServer string,
	credentialType string,
	payload []byte,
	report health.Report,
) (models.Cluster, models.Credential, time.Time, error) {
	checkedAt := time.Now().UTC()
	cluster := models.Cluster{
		ID:             uuid.NewString(),
		SourceType:     req.Mode,
		APIServer:      apiServer,
		DisplayName:    req.DisplayName,
		Remark:         req.Remark,
		Enabled:        true,
		Status:         "online",
		K8sVersion:     report.Summary.Version,
		NodeCount:      report.Summary.NodeCount,
		NamespaceCount: report.Summary.NamespaceCount,
		LastCheckedAt:  &checkedAt,
		LastError:      "",
		CreatedAt:      checkedAt,
		UpdatedAt:      checkedAt,
		Labels:         req.Labels,
	}

	envelope, err := s.crypto.Encrypt(payload)
	if err != nil {
		return models.Cluster{}, models.Credential{}, time.Time{}, fmt.Errorf("encrypt credential payload: %w", err)
	}

	credential := models.Credential{
		ClusterID:        cluster.ID,
		CredentialType:   credentialType,
		EncryptedPayload: envelope.Ciphertext,
		Nonce:            envelope.Nonce,
		KeyVersion:       envelope.KeyVersion,
		PayloadChecksum:  envelope.Checksum,
		CreatedAt:        checkedAt,
		UpdatedAt:        checkedAt,
	}

	return cluster, credential, checkedAt, nil
}

func inspectCredential(ctx context.Context, credentialType string, payload []byte) (health.Report, error) {
	bundle, err := clients.FromCredential(ctx, credentialType, payload)
	if err != nil {
		return health.Report{}, err
	}
	return health.InspectWithChecks(ctx, bundle, CapabilityChecks())
}
