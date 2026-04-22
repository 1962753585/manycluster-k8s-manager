package workloads

import (
	"bufio"
	"context"
	"io"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	podlogs "github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/logs"
)

func (s *PodService) Get(ctx context.Context, clusterID, namespace, podName string) (PodDetail, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "get pod")
	if err != nil {
		return PodDetail{}, err
	}
	item, err := bundle.Typed.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return PodDetail{}, err
	}
	events, err := listEvents(ctx, bundle, namespace, "Pod", podName)
	if err != nil {
		return PodDetail{}, err
	}
	return PodDetail{
		Name:       item.Name,
		Namespace:  item.Namespace,
		Status:     string(item.Status.Phase),
		NodeName:   item.Spec.NodeName,
		PodIP:      item.Status.PodIP,
		Labels:     item.Labels,
		CreatedAt:  item.CreationTimestamp.Time.UTC(),
		Containers: summarizeContainers(item.Spec.Containers),
		Events:     events,
	}, nil
}

func (s *PodService) Events(ctx context.Context, clusterID, namespace, podName string) ([]EventSummary, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "list pod events")
	if err != nil {
		return nil, err
	}
	return listEvents(ctx, bundle, namespace, "Pod", podName)
}

func (s *PodService) OpenLogStream(ctx context.Context, clusterID, namespace, podName, container string, tailLines, sinceSeconds *int64) (io.ReadCloser, error) {
	bundle, err := s.resolveCompatible(ctx, clusterID, "stream pod logs")
	if err != nil {
		return nil, err
	}
	return podlogs.Open(ctx, bundle, namespace, podName, podlogs.StreamOptions{
		Container:    container,
		Follow:       true,
		TailLines:    tailLines,
		SinceSeconds: sinceSeconds,
	})
}

func StreamLogLines(reader io.Reader, onLine func(string) error) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		if err := onLine(scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}
