package main

import (
	"fmt"
)

func ChannelBuffering() {

	// a buffered channel with a capacity means no more than (N) values can be hold before the goroutine is blocked
	messages := make(chan string, 2)

	messages <- "buffered"
	messages <- "channel"
	// messages <- "hello" // blocks forever here: "fatal error: all goroutines are asleep - deadlock!"
	//                       (a fatal error, recover() cannot catch it)

	fmt.Println(<-messages)
	fmt.Println(<-messages)
	// fmt.Println(<-messages) // same deadlock, the buffer is empty
}
