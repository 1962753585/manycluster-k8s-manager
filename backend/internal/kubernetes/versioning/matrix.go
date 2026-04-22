package versioning

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	SupportedMajor = 1
	MinMinor       = 28
	MaxMinor       = 36
)

var gitVersionPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)(?:\.(\d+))?`)

type Assessment struct {
	Raw           string `json:"raw"`
	Normalized    string `json:"normalized"`
	Major         int    `json:"major"`
	Minor         int    `json:"minor"`
	Patch         int    `json:"patch"`
	Supported     bool   `json:"supported"`
	TooOld        bool   `json:"tooOld"`
	TooNew        bool   `json:"tooNew"`
	NeedsFallback bool   `json:"needsFallback"`
	Message       string `json:"message"`
}

type MatrixEntry struct {
	Minor         int      `json:"minor"`
	Status        string   `json:"status"`
	PreferredAPIs []string `json:"preferredApis"`
	FallbackNotes []string `json:"fallbackNotes,omitempty"`
}

func Assess(raw string) Assessment {
	trimmed := strings.TrimSpace(raw)
	match := gitVersionPattern.FindStringSubmatch(trimmed)
	if len(match) == 0 {
		return Assessment{
			Raw:       raw,
			Supported: false,
			Message:   fmt.Sprintf("unable to parse Kubernetes version %q", raw),
		}
	}

	major, _ := strconv.Atoi(match[1])
	minor, _ := strconv.Atoi(match[2])
	patch := 0
	if match[3] != "" {
		patch, _ = strconv.Atoi(match[3])
	}

	assessment := Assessment{
		Raw:        raw,
		Normalized: fmt.Sprintf("v%d.%d.%d", major, minor, patch),
		Major:      major,
		Minor:      minor,
		Patch:      patch,
	}

	switch {
	case major != SupportedMajor || minor < MinMinor:
		assessment.TooOld = true
		assessment.Message = fmt.Sprintf(
			"Kubernetes %s is older than the supported window v%d.%d-v%d.%d",
			assessment.Normalized,
			SupportedMajor,
			MinMinor,
			SupportedMajor,
			MaxMinor,
		)
	case minor > MaxMinor:
		assessment.TooNew = true
		assessment.Message = fmt.Sprintf(
			"Kubernetes %s is newer than the validated window v%d.%d-v%d.%d",
			assessment.Normalized,
			SupportedMajor,
			MinMinor,
			SupportedMajor,
			MaxMinor,
		)
	default:
		assessment.Supported = true
		assessment.NeedsFallback = minor >= 35
		assessment.Message = fmt.Sprintf("Kubernetes %s is supported for MVP operations", assessment.Normalized)
		if assessment.NeedsFallback {
			assessment.Message += "; use discovery-based resolution before assuming preferred resources"
		}
	}

	return assessment
}

func EnsureSupported(raw string) error {
	assessment := Assess(raw)
	if assessment.Supported {
		return nil
	}
	return fmt.Errorf(assessment.Message)
}

func Matrix() []MatrixEntry {
	return []MatrixEntry{
		entry(28, "supported"),
		entry(29, "supported"),
		entry(30, "supported"),
		entry(31, "supported"),
		entry(32, "supported"),
		entry(33, "supported"),
		entry(34, "supported"),
		entry(35, "supported-with-discovery-guard", "Prefer discovery-driven GVR/GVK resolution for evolving resources."),
		entry(36, "supported-with-discovery-guard", "Keep using stable v1 APIs and fall back to RESTMapper discovery when group preferences drift."),
	}
}

func entry(minor int, status string, notes ...string) MatrixEntry {
	return MatrixEntry{
		Minor:  minor,
		Status: status,
		PreferredAPIs: []string{
			"apps/v1 Deployments",
			"apps/v1 StatefulSets",
			"apps/v1 DaemonSets",
			"batch/v1 Jobs",
			"batch/v1 CronJobs",
			"core/v1 Services",
			"core/v1 ConfigMaps",
			"core/v1 Secrets",
			"core/v1 PersistentVolumeClaims",
			"core/v1 Pods",
			"core/v1 Namespaces",
		},
		FallbackNotes: notes,
	}
}
