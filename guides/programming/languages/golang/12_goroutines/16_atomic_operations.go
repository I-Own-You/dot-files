package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// the primary mechanism for managing state is through channels, but
// there are other options such as sync/atomic package that provide functionality such as:
// 			atomic counters accessed by multiple goroutines

func AtomicOperations() {

	// we will use an atomic unsigned integer type (always positive)
	var ops atomic.Uint64

	//a wait group to help wait on all goroutines to finish
	var wg sync.WaitGroup

	// start 50 goroutines
	for range 50 {
		// add each goroutine to wait group
		wg.Go(func() {
			for range 1000 {
				// atomically increment our value
				ops.Add(1)
			}

		})
	}

	// wait until all goroutines are executed
	wg.Wait()

	// read an atomic with .Load(), it is safe even while other goroutines are still writing
	fmt.Println("ops:", ops.Load())
	// the print would be 50_000 because we used an atomic value that was modified by 50 gorotuines,
	// but since its an atomic value with atomic operation, goroutines will not interfere with each others value.
	//
	// if we would use a simple int variable, we would get another number, because,
	// a lot of gorotuines would interfere at the same time trying to increase the counter.
	//
	// moreover if we would execute our program with -race flag we would get the race condition error
}

// atomics are not free when many cores write the same value: the cache line holding it
// keeps being invalidated and bounced between cores. one fix of this would be:
// to count in a local variable per goroutine and add it to the shared counter once at the end.

// remember:
// L1 - per core (fastest)
// L2 - per core (fast)
// L3 - shared by all cores (slowest of the caches, still much faster than RAM)
