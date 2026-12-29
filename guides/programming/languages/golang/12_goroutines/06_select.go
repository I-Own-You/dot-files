package main

import (
	"fmt"
	"time"
)

// select in go lets you wait on multiple channels operations
// so combining goroutines with channels is a powerful way of handling things

func SelectGoroutines() {

	c1 := make(chan string)
	c2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		c1 <- "one"
	}()
	go func() {
		time.Sleep(2 * time.Second)
		c2 <- "two"
	}()

	for range 2 {
		// waits for any of the channel operation ready and executes the case.
		//
		// 1. "received one" is printed because c1 channel gets the value after 1 second
		// 2. "received two" is printed second on the second iteration of the loop since the first iteration
		//	   printed "received one" and exited the select
		//
		// select operates only on 1 case and exits.
		//
		// tip: if more than 1 channel operation is ready at the same time, go picks random one
		select {
		case msg1 := <-c1:
			fmt.Println("received", msg1)
		case msg2 := <-c2:
			fmt.Println("received", msg2)
		}
	}

	// 1. an empty select{} bolocks a goroutine without returning value since
	//	  it has no choices and awaits forever.
	// 2. its mainly needed when you want to hang a program so other goroutines do
	//    something but with no CPU usage, because select{} uses no cpu(mostly)
	// 3. select{} mainly bocks a goroutine and not necessarily an os thread since gos thread pool
	//    can deschedule goroutines on the same os thread which a goroutine was blocked, so other
	//    goroutines can work.
	// 4. select{} will still panic after the last goroutine(in program) was finished because no more
	//    goroutines exist and the last one(main) is the one that select{} blocks.
	// 5. select{} is rarely used, its better to have a synchronization tool like a channel, mutex, .etc
}
