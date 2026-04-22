package support

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"
)

func TestBuildOperationRecord(t *testing.T) {
	record := buildOperationRecord(
		"cluster.create",
		"success",
		nil,
		zap.String("requestId", "req-1"),
		zap.String("clusterId", "cluster-1"),
		zap.String("namespace", "default"),
		zap.String("message", "cluster created"),
	)

	if record.Action != "cluster.create" {
		t.Fatalf("unexpected action %q", record.Action)
	}
	if record.Status != "success" {
		t.Fatalf("unexpected status %q", record.Status)
	}
	if record.RequestID != "req-1" || record.ClusterID != "cluster-1" || record.Namespace != "default" {
		t.Fatalf("unexpected identity fields %#v", record)
	}
	if record.Message != "cluster created" {
		t.Fatalf("unexpected message %q", record.Message)
	}
}

func TestOperationRecorderAppendPersistsJSONL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "operation-records.jsonl")
	recorder := newOperationRecorder(path)
	recorder.append(OperationRecord{
		Action:  "cluster.delete",
		Status:  "failed",
		Message: "delete denied",
	})

	bytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	var record OperationRecord
	if err := json.Unmarshal(bytes[:len(bytes)-1], &record); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if record.Action != "cluster.delete" || record.Status != "failed" {
		t.Fatalf("unexpected persisted record %#v", record)
	}
}
