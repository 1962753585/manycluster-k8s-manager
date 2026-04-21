package models

import "time"

type Cluster struct {
	ID             string     `json:"id"`
	SourceType     string     `json:"sourceType"`
	APIServer      string     `json:"apiServer"`
	DisplayName    string     `json:"displayName"`
	Remark         string     `json:"remark,omitempty"`
	Enabled        bool       `json:"enabled"`
	Status         string     `json:"status"`
	K8sVersion     string     `json:"k8sVersion,omitempty"`
	NodeCount      int        `json:"nodeCount,omitempty"`
	NamespaceCount int        `json:"namespaceCount,omitempty"`
	LastCheckedAt  *time.Time `json:"lastCheckedAt,omitempty"`
	LastError      string     `json:"lastError,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	DeletedAt      *time.Time `json:"deletedAt,omitempty"`
	Labels         []Label    `json:"labels,omitempty"`
}

type Credential struct {
	ClusterID        string
	CredentialType   string
	EncryptedPayload []byte
	Nonce            []byte
	KeyVersion       string
	PayloadChecksum  string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Label struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
