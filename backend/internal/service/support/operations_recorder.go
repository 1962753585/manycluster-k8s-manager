package support

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	defaultOperationRecordPath = "./data/operation-records.jsonl"
	maxRetainedOperations      = 200
)

type OperationRecord struct {
	Action    string    `json:"action"`
	Status    string    `json:"status"`
	RequestID string    `json:"requestId,omitempty"`
	ClusterID string    `json:"clusterId,omitempty"`
	Namespace string    `json:"namespace,omitempty"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

type OperationRecorder struct {
	mu    sync.RWMutex
	items []OperationRecord
	path  string
}

var (
	recorderOnce sync.Once
	recorderInst *OperationRecorder
)

func operationRecorder() *OperationRecorder {
	recorderOnce.Do(func() {
		recorderInst = newOperationRecorder(resolveOperationRecordPath())
	})
	return recorderInst
}

func newOperationRecorder(path string) *OperationRecorder {
	return &OperationRecorder{
		items: make([]OperationRecord, 0, maxRetainedOperations),
		path:  path,
	}
}

func RecordOperation(action, status string, err error, fields ...zap.Field) {
	record := buildOperationRecord(action, status, err, fields...)
	operationRecorder().append(record)
}

func RecentOperations(limit int) []OperationRecord {
	return operationRecorder().recent(limit)
}

func (r *OperationRecorder) append(record OperationRecord) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items = append(r.items, record)
	if len(r.items) > maxRetainedOperations {
		r.items = append([]OperationRecord(nil), r.items[len(r.items)-maxRetainedOperations:]...)
	}

	if r.path == "" {
		return
	}

	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return
	}

	file, err := os.OpenFile(r.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer file.Close()

	bytes, err := json.Marshal(record)
	if err != nil {
		return
	}
	_, _ = file.Write(append(bytes, '\n'))
}

func (r *OperationRecorder) recent(limit int) []OperationRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if limit <= 0 || limit > len(r.items) {
		limit = len(r.items)
	}
	start := len(r.items) - limit
	if start < 0 {
		start = 0
	}

	window := r.items[start:]
	result := make([]OperationRecord, 0, len(window))
	for index := len(window) - 1; index >= 0; index-- {
		result = append(result, window[index])
	}
	return result
}

func buildOperationRecord(action, status string, err error, fields ...zap.Field) OperationRecord {
	encoded := encodeFields(fields)
	message := stringValue(encoded, "message")
	if message == "" && err != nil {
		message = err.Error()
	}
	if message == "" {
		message = action
	}

	return OperationRecord{
		Action:    action,
		Status:    status,
		RequestID: firstNonEmpty(stringValue(encoded, "requestId"), stringValue(encoded, "requestID")),
		ClusterID: stringValue(encoded, "clusterId"),
		Namespace: stringValue(encoded, "namespace"),
		Message:   message,
		Timestamp: time.Now().UTC(),
	}
}

func encodeFields(fields []zap.Field) map[string]any {
	encoder := zapcore.NewMapObjectEncoder()
	for _, field := range fields {
		field.AddTo(encoder)
	}
	return encoder.Fields
}

func resolveOperationRecordPath() string {
	if path := os.Getenv("MCM_OPERATION_RECORD_PATH"); path != "" {
		return path
	}
	return defaultOperationRecordPath
}

func stringValue(values map[string]any, key string) string {
	raw, ok := values[key]
	if !ok {
		return ""
	}
	text, ok := raw.(string)
	if ok {
		return text
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
