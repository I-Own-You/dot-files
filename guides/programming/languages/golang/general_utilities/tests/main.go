package main

import (
	"fmt"
)

// go testing package provides utilities for creating test for go applications
// there are a lot more info on the go docs and blog posts

// typically the functiion being tested on would be in its file somehwere else
func IntMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	fmt.Println(IntMin(1, 2))
}
