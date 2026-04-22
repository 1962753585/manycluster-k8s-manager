package resources

import (
	"context"
	"fmt"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes"
)

var namespaceWorkloadResources = []schema.GroupVersionResource{
	{Group: "", Version: "v1", Resource: "pods"},
	{Group: "apps", Version: "v1", Resource: "deployments"},
	{Group: "apps", Version: "v1", Resource: "statefulsets"},
	{Group: "apps", Version: "v1", Resource: "daemonsets"},
	{Group: "batch", Version: "v1", Resource: "jobs"},
	{Group: "batch", Version: "v1", Resource: "cronjobs"},
	{Group: "", Version: "v1", Resource: "services"},
	{Group: "", Version: "v1", Resource: "configmaps"},
	{Group: "", Version: "v1", Resource: "secrets"},
	{Group: "", Version: "v1", Resource: "persistentvolumeclaims"},
}

type NamespaceSummary struct {
	Name               string            `json:"name"`
	Status             string            `json:"status"`
	Labels             map[string]string `json:"labels"`
	Annotations        map[string]string `json:"annotations"`
	CreatedAt          time.Time         `json:"createdAt"`
	ResourceVersion    string            `json:"resourceVersion"`
	PodCount           int               `json:"podCount"`
	ServiceCount       int               `json:"serviceCount"`
	DeploymentCount    int               `json:"deploymentCount"`
	StatefulSetCount   int               `json:"statefulSetCount"`
	DaemonSetCount     int               `json:"daemonSetCount"`
	JobCount           int               `json:"jobCount"`
	CronJobCount       int               `json:"cronJobCount"`
	ConfigMapCount     int               `json:"configMapCount"`
	SecretCount        int               `json:"secretCount"`
	PersistentPVCCount int               `json:"persistentVolumeClaimCount"`
}

type NamespaceQuotaSummary struct {
	Name      string            `json:"name"`
	Hard      map[string]string `json:"hard"`
	Used      map[string]string `json:"used"`
	Scopes    []string          `json:"scopes"`
	CreatedAt time.Time         `json:"createdAt"`
}

type NamespaceDeleteRisk struct {
	Namespace        string         `json:"namespace"`
	BlockingCounts   map[string]int `json:"blockingCounts"`
	HasResourceQuota bool           `json:"hasResourceQuota"`
}

type NamespaceOverview struct {
	Namespace      NamespaceSummary        `json:"namespace"`
	ResourceCounts map[string]int          `json:"resourceCounts"`
	ResourceQuotas []NamespaceQuotaSummary `json:"resourceQuotas"`
	StorageClasses []string                `json:"storageClasses"`
	DeleteRisk     NamespaceDeleteRisk     `json:"deleteRisk"`
}

func ListNamespaces(ctx context.Context, client kubernetes.Interface) ([]NamespaceSummary, error) {
	list, err := client.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list namespaces: %w", err)
	}

	counts, err := namespaceResourceCounts(ctx, client)
	if err != nil {
		return nil, err
	}

	summaries := make([]NamespaceSummary, 0, len(list.Items))
	for _, item := range list.Items {
		summaries = append(summaries, summarizeNamespace(item, counts[item.Name]))
	}

	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].Name < summaries[j].Name
	})
	return summaries, nil
}

func GetNamespaceOverview(ctx context.Context, client kubernetes.Interface, dynamicCounter ResourceCounter, namespace string) (NamespaceOverview, error) {
	ns, err := client.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if err != nil {
		return NamespaceOverview{}, fmt.Errorf("get namespace %s: %w", namespace, err)
	}

	summaryCounts, err := namespaceCountsFor(ctx, client, namespace)
	if err != nil {
		return NamespaceOverview{}, err
	}
	summary := summarizeNamespace(*ns, summaryCounts)

	quotas, err := listQuotaSummaries(ctx, client, namespace)
	if err != nil {
		return NamespaceOverview{}, err
	}

	counts, err := CountResources(ctx, dynamicCounter, namespace, namespaceWorkloadResources)
	if err != nil {
		return NamespaceOverview{}, err
	}

	storageClasses, err := listStorageClasses(ctx, client)
	if err != nil {
		return NamespaceOverview{}, err
	}

	return NamespaceOverview{
		Namespace:      summary,
		ResourceCounts: counts,
		ResourceQuotas: quotas,
		StorageClasses: storageClasses,
		DeleteRisk: NamespaceDeleteRisk{
			Namespace:        namespace,
			BlockingCounts:   counts,
			HasResourceQuota: len(quotas) > 0,
		},
	}, nil
}

func CreateNamespace(ctx context.Context, client kubernetes.Interface, name string, labels, annotations map[string]string) (NamespaceSummary, error) {
	namespace := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name:        name,
			Labels:      labels,
			Annotations: annotations,
		},
	}
	created, err := client.CoreV1().Namespaces().Create(ctx, namespace, metav1.CreateOptions{})
	if err != nil {
		return NamespaceSummary{}, fmt.Errorf("create namespace %s: %w", name, err)
	}
	counts, err := namespaceCountsFor(ctx, client, created.Name)
	if err != nil {
		return NamespaceSummary{}, err
	}
	return summarizeNamespace(*created, counts), nil
}

func UpdateNamespace(ctx context.Context, client kubernetes.Interface, name string, labels, annotations map[string]string) (NamespaceSummary, error) {
	namespace, err := client.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return NamespaceSummary{}, fmt.Errorf("get namespace %s: %w", name, err)
	}
	namespace.Labels = labels
	namespace.Annotations = annotations

	updated, err := client.CoreV1().Namespaces().Update(ctx, namespace, metav1.UpdateOptions{})
	if err != nil {
		return NamespaceSummary{}, fmt.Errorf("update namespace %s: %w", name, err)
	}
	counts, err := namespaceCountsFor(ctx, client, updated.Name)
	if err != nil {
		return NamespaceSummary{}, err
	}
	return summarizeNamespace(*updated, counts), nil
}

func DeleteNamespace(ctx context.Context, client kubernetes.Interface, name string) error {
	if err := client.CoreV1().Namespaces().Delete(ctx, name, metav1.DeleteOptions{}); err != nil {
		return fmt.Errorf("delete namespace %s: %w", name, err)
	}
	return nil
}

func summarizeNamespace(namespace corev1.Namespace, counts namespaceCounts) NamespaceSummary {
	return NamespaceSummary{
		Name:               namespace.Name,
		Status:             string(namespace.Status.Phase),
		Labels:             namespace.Labels,
		Annotations:        namespace.Annotations,
		CreatedAt:          namespace.CreationTimestamp.Time.UTC(),
		ResourceVersion:    namespace.ResourceVersion,
		PodCount:           counts.Pods,
		ServiceCount:       counts.Services,
		DeploymentCount:    counts.Deployments,
		StatefulSetCount:   counts.StatefulSets,
		DaemonSetCount:     counts.DaemonSets,
		JobCount:           counts.Jobs,
		CronJobCount:       counts.CronJobs,
		ConfigMapCount:     counts.ConfigMaps,
		SecretCount:        counts.Secrets,
		PersistentPVCCount: counts.PVCs,
	}
}

type namespaceCounts struct {
	Pods         int
	Services     int
	Deployments  int
	StatefulSets int
	DaemonSets   int
	Jobs         int
	CronJobs     int
	ConfigMaps   int
	Secrets      int
	PVCs         int
}

func namespaceCountsFor(ctx context.Context, client kubernetes.Interface, namespace string) (namespaceCounts, error) {
	counts := map[string]namespaceCounts{}

	pods, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list pods in namespace %s: %w", namespace, err)
	}
	counts[namespace] = namespaceCounts{Pods: len(pods.Items)}

	services, err := client.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list services in namespace %s: %w", namespace, err)
	}
	current := counts[namespace]
	current.Services = len(services.Items)
	counts[namespace] = current

	deployments, err := client.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list deployments in namespace %s: %w", namespace, err)
	}
	current = counts[namespace]
	current.Deployments = len(deployments.Items)
	counts[namespace] = current

	statefulSets, err := client.AppsV1().StatefulSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list statefulsets in namespace %s: %w", namespace, err)
	}
	current = counts[namespace]
	current.StatefulSets = len(statefulSets.Items)
	counts[namespace] = current

	daemonSets, err := client.AppsV1().DaemonSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list daemonsets in namespace %s: %w", namespace, err)
	}
	current = counts[namespace]
	current.DaemonSets = len(daemonSets.Items)
	counts[namespace] = current

	jobs, err := client.BatchV1().Jobs(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list jobs in namespace %s: %w", namespace, err)
	}
	current = counts[namespace]
	current.Jobs = len(jobs.Items)
	counts[namespace] = current

	cronJobs, err := client.BatchV1().CronJobs(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list cronjobs in namespace %s: %w", namespace, err)
	}
	current = counts[namespace]
	current.CronJobs = len(cronJobs.Items)
	counts[namespace] = current

	configMaps, err := client.CoreV1().ConfigMaps(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list configmaps in namespace %s: %w", namespace, err)
	}
	current = counts[namespace]
	current.ConfigMaps = len(configMaps.Items)
	counts[namespace] = current

	secrets, err := client.CoreV1().Secrets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list secrets in namespace %s: %w", namespace, err)
	}
	current = counts[namespace]
	current.Secrets = len(secrets.Items)
	counts[namespace] = current

	pvcs, err := client.CoreV1().PersistentVolumeClaims(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return namespaceCounts{}, fmt.Errorf("list pvcs in namespace %s: %w", namespace, err)
	}
	current = counts[namespace]
	current.PVCs = len(pvcs.Items)
	counts[namespace] = current

	return counts[namespace], nil
}

func namespaceResourceCounts(ctx context.Context, client kubernetes.Interface) (map[string]namespaceCounts, error) {
	counts := map[string]namespaceCounts{}

	pods, err := client.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list pods across namespaces: %w", err)
	}
	for _, item := range pods.Items {
		current := counts[item.Namespace]
		current.Pods++
		counts[item.Namespace] = current
	}

	services, err := client.CoreV1().Services("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list services across namespaces: %w", err)
	}
	for _, item := range services.Items {
		current := counts[item.Namespace]
		current.Services++
		counts[item.Namespace] = current
	}

	deployments, err := client.AppsV1().Deployments("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list deployments across namespaces: %w", err)
	}
	for _, item := range deployments.Items {
		current := counts[item.Namespace]
		current.Deployments++
		counts[item.Namespace] = current
	}

	statefulSets, err := client.AppsV1().StatefulSets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list statefulsets across namespaces: %w", err)
	}
	for _, item := range statefulSets.Items {
		current := counts[item.Namespace]
		current.StatefulSets++
		counts[item.Namespace] = current
	}

	daemonSets, err := client.AppsV1().DaemonSets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list daemonsets across namespaces: %w", err)
	}
	for _, item := range daemonSets.Items {
		current := counts[item.Namespace]
		current.DaemonSets++
		counts[item.Namespace] = current
	}

	jobs, err := client.BatchV1().Jobs("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list jobs across namespaces: %w", err)
	}
	for _, item := range jobs.Items {
		current := counts[item.Namespace]
		current.Jobs++
		counts[item.Namespace] = current
	}

	cronJobs, err := client.BatchV1().CronJobs("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list cronjobs across namespaces: %w", err)
	}
	for _, item := range cronJobs.Items {
		current := counts[item.Namespace]
		current.CronJobs++
		counts[item.Namespace] = current
	}

	configMaps, err := client.CoreV1().ConfigMaps("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list configmaps across namespaces: %w", err)
	}
	for _, item := range configMaps.Items {
		current := counts[item.Namespace]
		current.ConfigMaps++
		counts[item.Namespace] = current
	}

	secrets, err := client.CoreV1().Secrets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list secrets across namespaces: %w", err)
	}
	for _, item := range secrets.Items {
		current := counts[item.Namespace]
		current.Secrets++
		counts[item.Namespace] = current
	}

	pvcs, err := client.CoreV1().PersistentVolumeClaims("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list pvcs across namespaces: %w", err)
	}
	for _, item := range pvcs.Items {
		current := counts[item.Namespace]
		current.PVCs++
		counts[item.Namespace] = current
	}

	return counts, nil
}

func listQuotaSummaries(ctx context.Context, client kubernetes.Interface, namespace string) ([]NamespaceQuotaSummary, error) {
	list, err := client.CoreV1().ResourceQuotas(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list resource quotas in namespace %s: %w", namespace, err)
	}

	result := make([]NamespaceQuotaSummary, 0, len(list.Items))
	for _, item := range list.Items {
		result = append(result, NamespaceQuotaSummary{
			Name:      item.Name,
			Hard:      quantityMap(item.Status.Hard),
			Used:      quantityMap(item.Status.Used),
			Scopes:    quotaScopes(item.Spec.Scopes),
			CreatedAt: item.CreationTimestamp.Time.UTC(),
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result, nil
}

func listStorageClasses(ctx context.Context, client kubernetes.Interface) ([]string, error) {
	list, err := client.StorageV1().StorageClasses().List(ctx, metav1.ListOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("list storage classes: %w", err)
	}

	names := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		names = append(names, item.Name)
	}
	sort.Strings(names)
	return names, nil
}

func quantityMap(values corev1.ResourceList) map[string]string {
	result := make(map[string]string, len(values))
	for key, value := range values {
		result[string(key)] = value.String()
	}
	return result
}

func quotaScopes(scopes []corev1.ResourceQuotaScope) []string {
	result := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		result = append(result, string(scope))
	}
	return result
}
