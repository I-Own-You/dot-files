package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// exec package provides working with different non-go processes, like subcommands that would be useful for go.

// useful when we need an external process accessible to a running Go process.

// 1. use exec.CommandContext to kill a process on timeout.
// 2. never build a "bash -c" string from user input (command injection).

func SpawningProcesses() {
	dateCmd := exec.Command("date")

	dateOut, err := dateCmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println("> date")
	fmt.Println(string(dateOut))

	_, err = exec.Command("date", "-x").Output()
	if err != nil {
		switch e := err.(type) {
		case *exec.Error:
			fmt.Println("failed executing:", err)
		case *exec.ExitError:
			fmt.Println("command exit rc =", e.ExitCode())
		default:
			panic(err)
		}
	}

	grepCmd := exec.Command("grep", "hello")

	// the simple way to feed input. (StdinPipe/StdoutPipe are for streaming,
	// there check every error and read all output BEFORE calling Wait)
	grepCmd.Stdin = strings.NewReader("hello grep\ngoodbye grep hello")

	grepBytes, err := grepCmd.Output()
	if err != nil {
		panic(err)
	}

	fmt.Println("> grep hello")
	fmt.Println(string(grepBytes))

	lsCmd := exec.Command("bash", "-c", "ls -a -l -h")
	lsOut, err := lsCmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println("> ls -a -l -h")
	fmt.Println(string(lsOut))
}
