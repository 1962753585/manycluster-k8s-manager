package registry

import (
	"context"
	"fmt"
	"sync"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/kubernetes/clients"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/repositories"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/security/crypto"
)

type Registry struct {
	repo   *repositories.ClusterRepository
	crypto *crypto.AESGCM

	mu      sync.RWMutex
	clients map[string]*clients.Bundle
}

func New(repo *repositories.ClusterRepository, cryptoSvc *crypto.AESGCM) *Registry {
	return &Registry{
		repo:    repo,
		crypto:  cryptoSvc,
		clients: make(map[string]*clients.Bundle),
	}
}

func (r *Registry) Resolve(ctx context.Context, clusterID string) (*clients.Bundle, error) {
	r.mu.RLock()
	bundle, ok := r.clients[clusterID]
	r.mu.RUnlock()
	if ok {
		return bundle, nil
	}

	cluster, credential, err := r.repo.Get(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	if !cluster.Enabled {
		return nil, fmt.Errorf("cluster %s is disabled", clusterID)
	}
	plain, err := r.crypto.Decrypt(credential.EncryptedPayload, credential.Nonce)
	if err != nil {
		return nil, fmt.Errorf("decrypt cluster credential: %w", err)
	}
	bundle, err = clients.FromCredential(ctx, credential.CredentialType, plain)
	if err != nil {
		return nil, fmt.Errorf("create client bundle: %w", err)
	}

	r.mu.Lock()
	r.clients[clusterID] = bundle
	r.mu.Unlock()
	return bundle, nil
}

func (r *Registry) Evict(clusterID string) {
	r.mu.Lock()
	delete(r.clients, clusterID)
	r.mu.Unlock()
}
