package logs

import (
	"context"
	"fmt"
	"io"

	corev1 "k8s.io/api/core/v1"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
)

type StreamOptions struct {
	Container    string
	Follow       bool
	TailLines    *int64
	SinceSeconds *int64
}

func Open(ctx context.Context, bundle *clients.Bundle, namespace, podName string, opts StreamOptions) (io.ReadCloser, error) {
	request := bundle.Typed.CoreV1().Pods(namespace).GetLogs(podName, &corev1.PodLogOptions{
		Container:    opts.Container,
		Follow:       opts.Follow,
		TailLines:    opts.TailLines,
		SinceSeconds: opts.SinceSeconds,
	})

	stream, err := request.Stream(ctx)
	if err != nil {
		return nil, fmt.Errorf("open pod log stream: %w", err)
	}
	return stream, nil
}
