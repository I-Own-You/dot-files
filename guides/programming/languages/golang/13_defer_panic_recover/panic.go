package main

import "os"

// 1. a panic means something went unexpectedly wrong

// 2. panic is used to fail fast on errors that should not occur during normal operations, or
//    we are not yet ready to handle it

func panicc() {

	// uncomment to see it, everything below a panic is unreachable
	// panic("a problem")

	// typically we panic when we get unexpected errors or if we dont want to handle them
	_, err := os.Create("/tmp/file")
	if err != nil {
		panic(err)
	}
}
