package main

import (
	"os"
	"os/exec"
	"syscall"
)

// sometimes we just want to completely replace the current Go process, with another (perhaps non-Go) one,
// to do this we’ll use Go’s implementation of the classic exec function.

func ReplaceGoWithOtherProcess() {

	// 1. for our example we’ll exec ls.
	// 2. go requires an absolute path to the binary we want to execute,
	// 3. so we’ll use exec.LookPath to find it (probably /bin/ls).
	binary, lookErr := exec.LookPath("ls")
	if lookErr != nil {
		panic(lookErr)
	}

	// 4. exec requires arguments in slice form (as opposed to one big string).
	//    We’ll give ls a few common arguments.
	// 5. note that the first argument should be the program name.
	args := []string{"ls", "-a", "-l", "-h"}

	// 6. exec also needs a set of environment variables to use.
	// 7. Here we just provide our current environment.
	env := os.Environ()

	// 8. here’s the actual syscall.Exec call.
	// 9. If this call is successful,
	//    the execution of our process will end here and be replaced by the /bin/ls -a -l -h process.
	// 10. if there is an error we’ll get a return value.
	// 11. usually you will use a string of absolute path of the binary and not a variable
	execErr := syscall.Exec(binary, args, env)
	if execErr != nil {
		panic(execErr)
	}

	// note that Go does not offer a classic Unix fork function.
	// usually this isn’t an issue though, since starting goroutines, spawning processes, and
	// exec’ing processes covers most use cases for fork.
}
