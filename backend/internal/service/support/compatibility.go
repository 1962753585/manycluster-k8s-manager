package support

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/versioning"
)

var fallbackAuditLogger = buildFallbackAuditLogger()

func EnsureSupportedCluster(ctx context.Context, bundle *clients.Bundle, operation string) (versioning.Assessment, error) {
	serverVersion, err := bundle.ServerVersion()
	if err != nil {
		return versioning.Assessment{}, fmt.Errorf("discover cluster version for %s: %w", operation, err)
	}

	assessment := versioning.Assess(serverVersion.GitVersion)
	if !assessment.Supported {
		return assessment, fmt.Errorf("%s: %s", operation, assessment.Message)
	}
	return assessment, nil
}

func CompatibilityPayload(rawVersion string) map[string]any {
	assessment := versioning.Assess(rawVersion)
	return map[string]any{
		"assessment": assessment,
		"matrix":     versioning.Matrix(),
	}
}

func Audit(action string, fields ...zap.Field) {
	auditLogger().Info("audit event", append([]zap.Field{zap.String("action", action)}, fields...)...)
	RecordOperation(action, "success", nil, fields...)
}

func AuditFailure(action string, err error, fields ...zap.Field) {
	auditLogger().Warn("audit failure", append([]zap.Field{
		zap.String("action", action),
		zap.Error(err),
	}, fields...)...)
	RecordOperation(action, "failed", err, fields...)
}

func auditLogger() *zap.Logger {
	global := zap.L()
	if global != nil && (global.Core().Enabled(zap.InfoLevel) || global.Core().Enabled(zap.WarnLevel) || global.Core().Enabled(zap.ErrorLevel)) {
		return global
	}
	return fallbackAuditLogger
}

func buildFallbackAuditLogger() *zap.Logger {
	cfg := zap.NewProductionConfig()
	cfg.DisableCaller = true
	cfg.DisableStacktrace = true
	logger, err := cfg.Build()
	if err != nil {
		return zap.NewNop()
	}
	return logger
}
