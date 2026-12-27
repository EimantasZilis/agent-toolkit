// Package backend coordinates installation service calls during TUI shutdown.
package backend

import (
	"context"
	"fmt"
	"sync"

	"github.com/EimantasZilis/agent-toolkit/internal/catalog"
	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

// Service provides installation operations consumed by the TUI.
type Service interface {
	Catalog() (*catalog.Catalog, error)
	Status(context.Context) (install.Status, error)
	Preview(context.Context, install.Request) (install.Preview, error)
	Apply(context.Context, install.Preview, install.Confirmations) (install.Status, error)
}

// Tracked prevents new mutations after shutdown and waits for an active
// transaction when the terminal closes before its result can reach the model.
type Tracked struct {
	Service
	mu      sync.Mutex
	closing bool
	active  sync.WaitGroup
}

// Apply tracks the mutation until it finishes or rejects it if shutdown has begun.
func (b *Tracked) Apply(ctx context.Context, p install.Preview, c install.Confirmations) (install.Status, error) {
	b.mu.Lock()
	if b.closing {
		b.mu.Unlock()
		return install.Status{}, fmt.Errorf("UI closed before apply started")
	}
	b.active.Add(1)
	b.mu.Unlock()
	defer b.active.Done()
	return b.Service.Apply(ctx, p, c)
}

// Close waits for active mutations and prevents new ones.
func (b *Tracked) Close() {
	b.mu.Lock()
	b.closing = true
	b.mu.Unlock()
	b.active.Wait()
}

// Track wraps service with coordinated shutdown.
func Track(service Service) *Tracked { return &Tracked{Service: service} }
