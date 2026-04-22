package platform

import (
	"context"

	"go.uber.org/zap"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/service/support"
)

const (
	defaultRecentOperationLimit = 20
	maxRecentOperationLimit     = 100
)

type OperationService struct{}

func NewOperationService() *OperationService {
	return &OperationService{}
}

func (s *OperationService) RecordSuccess(_ context.Context, action string, fields ...zap.Field) {
	support.RecordOperation(action, "success", nil, fields...)
}

func (s *OperationService) RecordFailure(_ context.Context, action string, err error, fields ...zap.Field) {
	support.RecordOperation(action, "failed", err, fields...)
}

func (s *OperationService) Recent(_ context.Context, limit int) []support.OperationRecord {
	records := support.RecentOperations(normalizeRecentLimit(limit))
	return append([]support.OperationRecord(nil), records...)
}

func normalizeRecentLimit(limit int) int {
	if limit <= 0 {
		return defaultRecentOperationLimit
	}
	if limit > maxRecentOperationLimit {
		return maxRecentOperationLimit
	}
	return limit
}
