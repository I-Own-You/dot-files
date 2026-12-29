package main

import "fmt"

// instead of sharing memory and locking it, ONE goroutine owns the data
// and the others send it requests over channels.
// "do not communicate by sharing memory, share memory by communicating"

type readOp struct {
	key  int
	resp chan int
}

type writeOp struct {
	key, val int
	resp     chan struct{}
}

func StatefulGoroutines() {
	reads := make(chan readOp)
	writes := make(chan writeOp)
	done := make(chan struct{})
	defer close(done) // stops the owner, so it doesnt leak

	go func() {
		state := map[int]int{} // only this goroutine touches it, no mutex needed
		for {
			select {
			case r := <-reads:
				r.resp <- state[r.key]
			case w := <-writes:
				state[w.key] = w.val
				w.resp <- struct{}{}
			case <-done:
				return
			}
		}
	}()

	w := writeOp{key: 1, val: 10, resp: make(chan struct{})}
	writes <- w
	<-w.resp

	r := readOp{key: 1, resp: make(chan int)}
	reads <- r
	fmt.Println("value:", <-r.resp) // 10
}
