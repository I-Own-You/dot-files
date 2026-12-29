//  1. we need this package as "main" since we do "go run " in the generate directive, only "main" can be
//     built and executed as a binary, other package names are always libraries.
//  2. another option would be to leave here the "generatar" package, create a folder "cmd" and there you could
//     have a file with "main" package where you use the logic from "generator" package
package main

import "os"

func main() {
	os.WriteFile("generated.txt", []byte("Hello!"), 0644)
}
