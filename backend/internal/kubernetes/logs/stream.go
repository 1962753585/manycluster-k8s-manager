package logs

import (
	"context"
	"fmt"
	"io"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
)

type StreamOptions struct {
	Container    string
	Follow       bool
	TailLines    *int64
	SinceSeconds *int64
}

func Open(ctx context.Context, bundle *clients.Bundle, namespace, podName string, opts StreamOptions) (io.ReadCloser, error) {
	if err := validateStreamOptions(opts); err != nil {
		return nil, err
	}

	pod, err := bundle.Typed.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("get pod for log stream: %w", err)
	}

	container, err := resolveContainerName(pod, opts.Container)
	if err != nil {
		return nil, err
	}

	request := bundle.Typed.CoreV1().Pods(namespace).GetLogs(podName, &corev1.PodLogOptions{
		Container:    container,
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

func validateStreamOptions(opts StreamOptions) error {
	if opts.TailLines != nil && *opts.TailLines < 0 {
		return fmt.Errorf("tailLines must be greater than or equal to 0")
	}
	if opts.SinceSeconds != nil && *opts.SinceSeconds < 0 {
		return fmt.Errorf("sinceSeconds must be greater than or equal to 0")
	}
	return nil
}

func resolveContainerName(pod *corev1.Pod, requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	if requested != "" {
		if containerExists(pod, requested) {
			return requested, nil
		}
		return "", fmt.Errorf("container %q not found in pod %s", requested, pod.Name)
	}

	if defaultName := strings.TrimSpace(pod.Annotations["kubectl.kubernetes.io/default-container"]); defaultName != "" && containerExists(pod, defaultName) {
		return defaultName, nil
	}

	if len(pod.Spec.Containers) == 1 {
		return pod.Spec.Containers[0].Name, nil
	}
	return "", nil
}

func containerExists(pod *corev1.Pod, name string) bool {
	for _, container := range pod.Spec.Containers {
		if container.Name == name {
			return true
		}
	}
	for _, container := range pod.Spec.InitContainers {
		if container.Name == name {
			return true
		}
	}
	for _, container := range pod.Spec.EphemeralContainers {
		if container.Name == name {
			return true
		}
	}
	return false
}
