package main

import (
	"context"
	"fmt"
	"sync"
)

// sync.RWMutex: many readers OR one writer
type cache struct {
	mu sync.RWMutex
	m  map[string]string
}

func (c *cache) get(k string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.m[k]
	return v, ok
}

// generate shows how to avoid a GOROUTINE LEAK: every goroutine you start needs a way to end.
func generate(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 0; ; i++ {
			select {
			case out <- i:
			case <-ctx.Done(): // without this it blocks forever once nobody reads
				return
			}
		}
	}()
	return out
}

func MoreSync() {
	c := &cache{m: map[string]string{"a": "apple"}}
	fmt.Println(c.get("a"))

	// runs the function only once, no matter how many callers
	load := sync.OnceValue(func() string {
		fmt.Println("loading...")
		return "config"
	})
	fmt.Println(load(), load())

	// a buffered channel as a semaphore: at most 2 goroutines work at once
	sem := make(chan struct{}, 2)
	var wg sync.WaitGroup
	for i := range 5 {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			fmt.Println("job", i)
		})
	}
	wg.Wait()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for v := range generate(ctx) {
		if v == 3 {
			break
		}
		fmt.Println(v)
	}

	// find data races with: go run -race .   and   go test -race ./...
}
