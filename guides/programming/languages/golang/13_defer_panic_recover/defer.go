package main

import (
	"fmt"
	"os"
)

// 1. defer is used when you need to execute something as a cleanup or at the end of function scope

// 2. bear in mind that it runs when the surrounding FUNCTION returns (not a block or loop iteration),
//    it does not wait for goroutines

// 3. the arguments of a deferred call are evaluated immediately,

// 4. os.exit() will stop defer from working.

func deferr() {

	f := createFile("/tmp/defer.txt")
	// here we defer the closing operation until the whole main() process is not finished
	// so we wait writeFile(f) to finish
	defer closeFile(f)
	writeFile(f)
}

func createFile(p string) *os.File {
	fmt.Println("creating")
	f, err := os.Create(p)
	if err != nil {
		panic(err)
	}
	return f
}

func writeFile(f *os.File) {
	fmt.Println("writing")
	fmt.Fprintln(f, "data")
}

func closeFile(f *os.File) {
	fmt.Println("closing")
	err := f.Close()

	// even when defering we anyway need to check for errors just in case
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// multiple defers in a program are executing from bottom to top
}
