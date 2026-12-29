package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func Signals() {

	// channel could be empty, but .Notify need at least 1 capacity because at least 1 signal is expected
	sigs := make(chan os.Signal, 1)

	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	done := make(chan bool)

	go func() {
		sig := <-sigs
		fmt.Println()
		fmt.Println(sig)
		done <- true
	}()

	fmt.Println("awaiting signal")
	<-done
	fmt.Println("exiting")
}

// shorter for real apps: ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
// see the http example project.
