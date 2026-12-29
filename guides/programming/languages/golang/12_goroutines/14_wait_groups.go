package main

import (
	"fmt"
	"sync"
	"time"
)

// to wait for multiple goroutines to finish we can use wait groups

// our worker
func workerrr(id int) {
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

func WaitGroups() {

	// this would be our wait group that will wait for all gorotuines to finish
	// if you plan to pass waitgroup to a function, it should be through a pointer
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		// since Go 1.25, wg.Go does Add(1), starts the goroutine and calls Done() for you
		wg.Go(func() { workerrr(i) })

		// the old manual way, you will still see it everywhere:
		//
		// wg.Add(1) // BEFORE the go statement, never inside the goroutine
		// go func() {
		// 	defer wg.Done()
		// 	workerrr(i)
		// }()
	}

	// wg.Wait() does not collect errors. for that see golang.org/x/sync/errgroup
	// errgroup pretty decent and useful package for returning errors from goroutines and canceling
	// other goroutines context if any gorotuine fails

	// block until the wait group counter goes to 0 (means all goroutines executed)
	wg.Wait()

}
