package main

import (
	"fmt"
	"time"
)

// a goroutine is a lightweight thread execution

// the Go scheduler is called G-M-P:
//   G = goroutine, M = OS thread, P = "processor", the permission to run Go code.
// 1. there are GOMAXPROCS Ps (by default the number of CPUs), each with a local run queue,
//    plus one global run queue. many goroutines are multiplexed on few threads.
// 2. a P with nothing to do steals goroutines from other Ps or takes from the global queue.
// 3. network IO goes through the netpoller: the goroutine is parked, the thread runs others.
// 4. a blocking syscall (like most file IO) blocks its thread, but the P is handed to
//    another thread so other goroutines keep running.
// 5. switching goroutines happens in user space, much cheaper than an OS thread switch,
//    this is why Go is great for IO bound work.
// 6. goroutines are preempted, a busy loop cannot hog a P forever.

// each goroutine starts with a small stack (2KB) which grows (and shrinks) as needed

// OS threads by comparison usually reserve megabytes of stack

func f(from string) {
	for i := range 3 {
		fmt.Println(from, ":", i)
	}
}

func goroutines() {
	// a normal call, runs in the current (main) goroutine and finishes before we continue
	f("direct")

	// "go" starts a new goroutine that runs concurrently (not necessarily on a new thread)
	go f("goroutine")

	// goroutines from anonymous functions work too, their output order is not guaranteed
	go func(msg string) {
		fmt.Println(msg)
	}("going")

	// sleeping to wait is only for simple things, use channels or a WaitGroup for complex tasks
	time.Sleep(time.Second)
	fmt.Println("done")

	// when main returns, all other goroutines are killed
}
