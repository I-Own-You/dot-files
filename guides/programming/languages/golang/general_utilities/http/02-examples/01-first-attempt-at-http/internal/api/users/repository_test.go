package users

import (
	"sync"
	"testing"
)

// run with: go test -race ./...
func TestConcurrentCreate(t *testing.T) {
	service := NewService(NewRepository())

	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if _, err := service.Create(t.Context(), "Ana"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	if _, err := service.Get(t.Context(), 100); err != nil {
		t.Fatalf("expected 100 unique users: %v", err)
	}
}
