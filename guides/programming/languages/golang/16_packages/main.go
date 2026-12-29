// every go programm is made up of packages.
// the start of the programm is always in the main package
package main

import (
	"fmt"
	"math/rand/v2" // "v2" is a version, the package name is still rand.
	//				  the last name is the package name you can start using, here its rand, "/" is a delimeter.
	//			      "math" itself is a package too, and it contains another package "rand" which is imported
)

func main() {
	fmt.Println("My favorite number is", rand.IntN(10))
}

// there is also a function that will run after all variables are initialized (outside of functions)
// in all packages, and after all packages are imported, before the main() execution. (global variables)
//
// if none of the init functions kills the program (log.Fatal, panic, os.Exit),
// the order is:
//      		1. init functions from imported packages
//      		2. init functions from current package in case there are multiple files of same pkg,
//				   they run in the order files are given to the compiler (by filename), dont rely on it.
//      		3. if more than 1 init function in the same file, it executes from top to bottom

var S string

func init() {
	if S == "" {
		fmt.Println(1)
	}
}
