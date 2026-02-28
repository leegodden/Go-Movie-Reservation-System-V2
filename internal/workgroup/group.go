// Package workgroup provides a mechanism for controlling the lifetime
// of a set of related goroutines.
package workgroup

import "sync"

// Group manages a set of goroutines with related lifetimes.
// The zero value is fully usable without initialisation.

type Group struct {
	fn []func(<-chan struct{}) error
}

// Add is used to register a function to the Group.
// The function will be executed in its own goroutine when Run is called.
func (g *Group) Add(fn func(<-chan struct{}) error) {
	g.fn = append(g.fn, fn)
}

// Run executes each registered function in its own goroutine.
// It blocks until all functions have returned.
func (g *Group) Run() error {
	if len(g.fn) < 1 {
		return nil
	}

	var wg sync.WaitGroup
	wg.Add(len(g.fn))

	stop := make(chan struct{})
	result := make(chan error, len(g.fn))

	for _, fn := range g.fn {
		go func(fn func(<-chan struct{}) error) {
			defer wg.Done()
			result <- fn(stop)
		}(fn)
	}

	defer wg.Wait()
	defer close(stop)
	return <-result
}
