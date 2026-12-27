package backend

import (
	"context"
	"testing"

	"github.com/EimantasZilis/agent-toolkit/internal/install"
)

type blockingBackend struct {
	Service
	entered, release chan struct{}
}

func (b *blockingBackend) Apply(context.Context, install.Preview, install.Confirmations) (install.Status, error) {
	close(b.entered)
	<-b.release
	return install.Status{}, nil
}

func TestShutdownTracksActiveTransaction(t *testing.T) {
	b := &blockingBackend{entered: make(chan struct{}), release: make(chan struct{})}
	tracked := Track(b)
	applied, closed := make(chan error, 1), make(chan struct{})
	go func() {
		_, err := tracked.Apply(context.Background(), install.Preview{}, install.Confirmations{})
		applied <- err
	}()
	<-b.entered
	go func() { tracked.Close(); close(closed) }()
	select {
	case <-closed:
		t.Fatal("shutdown abandoned active apply")
	default:
	}
	close(b.release)
	if err := <-applied; err != nil {
		t.Fatal(err)
	}
	<-closed
	if _, err := tracked.Apply(context.Background(), install.Preview{}, install.Confirmations{}); err == nil {
		t.Fatal("apply began after shutdown")
	}
}
