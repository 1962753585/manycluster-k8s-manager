package contract

type Label struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type KubeconfigClusterCreateRequest struct {
	Mode              string   `json:"mode"`
	KubeconfigContent string   `json:"kubeconfigContent"`
	Contexts          []string `json:"contexts"`
	DisplayName       string   `json:"displayName"`
	Labels            []Label  `json:"labels"`
	Remark            string   `json:"remark"`
}

type TokenClusterCreateRequest struct {
	Mode          string  `json:"mode"`
	APIServer     string  `json:"apiServer"`
	Token         string  `json:"token"`
	CABundle      string  `json:"caBundle"`
	SkipTLSVerify bool    `json:"skipTlsVerify"`
	DisplayName   string  `json:"displayName"`
	Labels        []Label `json:"labels"`
	Remark        string  `json:"remark"`
}

type ClusterUpdateRequest struct {
	DisplayName string  `json:"displayName"`
	Labels      []Label `json:"labels"`
	Remark      string  `json:"remark"`
}

type Cluster struct {
	ID             string  `json:"id"`
	DisplayName    string  `json:"displayName"`
	SourceType     string  `json:"sourceType"`
	APIServer      string  `json:"apiServer"`
	Status         string  `json:"status"`
	Enabled        bool    `json:"enabled"`
	K8sVersion     string  `json:"k8sVersion,omitempty"`
	NodeCount      int     `json:"nodeCount"`
	NamespaceCount int     `json:"namespaceCount"`
	LastCheckedAt  string  `json:"lastCheckedAt,omitempty"`
	LastError      string  `json:"lastError,omitempty"`
	Remark         string  `json:"remark,omitempty"`
	Labels         []Label `json:"labels"`
}

type ClusterDetail struct {
	Cluster
	Permissions map[string]bool `json:"permissions,omitempty"`
}

type ClusterNode struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type ClusterNamespace struct {
	Name string `json:"name"`
}

type ClusterOverview struct {
	Cluster         Cluster            `json:"cluster"`
	Nodes           []ClusterNode      `json:"nodes"`
	Namespaces      []ClusterNamespace `json:"namespaces"`
	ResourceSummary map[string]int     `json:"resourceSummary"`
}
