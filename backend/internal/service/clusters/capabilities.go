package clusters

import "github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/health"

type CapabilityDescriptor struct {
	Key         string `json:"key"`
	Group       string `json:"group,omitempty"`
	Namespace   string `json:"namespace,omitempty"`
	Verb        string `json:"verb"`
	Resource    string `json:"resource"`
	Description string `json:"description"`
}

func CapabilityChecks() []health.CapabilityCheck {
	checks := health.DefaultCapabilityChecks()
	cloned := make([]health.CapabilityCheck, len(checks))
	copy(cloned, checks)
	return cloned
}

func CapabilityCatalog() []CapabilityDescriptor {
	checks := CapabilityChecks()
	items := make([]CapabilityDescriptor, 0, len(checks))
	for _, check := range checks {
		items = append(items, CapabilityDescriptor{
			Key:         check.Key,
			Group:       check.Group,
			Namespace:   check.Namespace,
			Verb:        check.Verb,
			Resource:    check.Resource,
			Description: check.Description,
		})
	}
	return items
}

func CapabilityDescriptions() map[string]string {
	catalog := CapabilityCatalog()
	descriptions := make(map[string]string, len(catalog))
	for _, item := range catalog {
		descriptions[item.Key] = item.Description
	}
	return descriptions
}
