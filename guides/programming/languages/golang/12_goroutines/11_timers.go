package main

import (
	"fmt"
	"time"
)

// there is a way to execute go code at some point in the future or at some interval,
// this can be achieved with gos builtin timer and ticker

// since Go 1.23 unused timers/tickers are garbage collected even without Stop()
func timers() {

	// 1. a timer is an event in the future, you tell how long to wait before the execution.
	//    and it provides a channel that will be notified when to execute
	// 2. timer starts here, at the definition
	timer1 := time.NewTimer(2 * time.Second)

	// this line will block the current goroutine and unblock it when the timer finishes and,
	// continues the execution of the program.
	<-timer1.C
	fmt.Println("Timer 1 fired")

	timer2 := time.NewTimer(time.Second)
	go func() {
		// here you blocked the goroutine until timer finishes and gorotuine is unblocked
		<-timer2.C
		fmt.Println("Timer 2 fired")
	}()
	// here you stopped the timer so it wont execute the code after <-timer2.C.
	// timer.Stop() returns true if stopped, false if not or already expired
	stop2 := timer2.Stop()
	if stop2 {
		fmt.Println("Timer 2 stopped")
	}

	// wait 2 seconds to truly show that the timer is stopped
	time.Sleep(2 * time.Second)
}
