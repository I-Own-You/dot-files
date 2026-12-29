package main

import (
	"fmt"

	// 1. here we can use "bye" module that is in our workspace without using "replace" directive.
	// 2. you initialize a workspace, add modules that you want to be available in all workspace.
	// 3. you import them where you need and thats it.
	"example/bye"

	"golang.org/x/example/hello/reverse"
)

// [go work init]

func main() {
	fmt.Println(reverse.String("Hello"))
	bye.Hello()
}
