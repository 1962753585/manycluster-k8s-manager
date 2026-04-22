package health

type CapabilityCheck struct {
	Key         string
	Group       string
	Namespace   string
	Verb        string
	Resource    string
	Description string
}

func DefaultCapabilityChecks() []CapabilityCheck {
	return []CapabilityCheck{
		{
			Key:         "clusterRead",
			Verb:        "list",
			Resource:    "namespaces",
			Description: "Read cluster-scoped namespace inventory",
		},
		{
			Key:         "namespaceCreate",
			Verb:        "create",
			Resource:    "namespaces",
			Description: "Create namespaces in the managed cluster",
		},
		{
			Key:         "workloadRead",
			Group:       "apps",
			Namespace:   "default",
			Verb:        "list",
			Resource:    "deployments",
			Description: "Read workload resources in namespace scope",
		},
		{
			Key:         "workloadUpdate",
			Group:       "apps",
			Namespace:   "default",
			Verb:        "update",
			Resource:    "deployments",
			Description: "Update workload specs such as replica counts and rollout restarts",
		},
		{
			Key:         "workloadDelete",
			Group:       "apps",
			Namespace:   "default",
			Verb:        "delete",
			Resource:    "deployments",
			Description: "Delete workloads",
		},
		{
			Key:         "serviceManage",
			Namespace:   "default",
			Verb:        "list",
			Resource:    "services",
			Description: "Read service resources",
		},
		{
			Key:         "configMapManage",
			Namespace:   "default",
			Verb:        "list",
			Resource:    "configmaps",
			Description: "Read ConfigMaps for YAML-native management",
		},
		{
			Key:         "secretManage",
			Namespace:   "default",
			Verb:        "list",
			Resource:    "secrets",
			Description: "Read Secrets for masked configuration management",
		},
		{
			Key:         "persistentClaims",
			Namespace:   "default",
			Verb:        "list",
			Resource:    "persistentvolumeclaims",
			Description: "Read PVC inventory and attachment state",
		},
		{
			Key:         "resourceRead",
			Namespace:   "default",
			Verb:        "list",
			Resource:    "pods",
			Description: "Read Pod inventory and status",
		},
		{
			Key:         "logStreamRead",
			Namespace:   "default",
			Verb:        "get",
			Resource:    "pods/log",
			Description: "Read Pod log streams",
		},
		{
			Key:         "yamlApply",
			Namespace:   "default",
			Verb:        "create",
			Resource:    "configmaps",
			Description: "Create resources through YAML apply flow",
		},
	}
}
