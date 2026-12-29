package main

import "fmt"

// when using channels as function parameters,
// you can specify if a channel is meant to only send or receive values.

// here, pings parameter accepts a send only channel, receiving from it does not compile
func ping(pings chan<- string, msg string) {
	pings <- msg
}

// pings parameter is receive only
// pongs parameter is send only (misuse is a compile error, not a panic)
func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg // pongs <- <-pings, would work also
}

func ChannelDirections() {
	pings := make(chan string, 1)
	pongs := make(chan string, 1)
	ping(pings, "passed message")
	pong(pings, pongs)
	fmt.Println(<-pongs)
}
