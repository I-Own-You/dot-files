package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ScannerExample() {

	// 1. scanner is a handy way to work with files, mainly for its tokenization(filters)
	// 2. its mainly used to read by lines/words but has other options too.
	// 3. its not as efficient as buffio.reader/writer but nicer way for simple and easy things.
	scanner := bufio.NewScanner(os.Stdin)

	// a single line is limited to 64KB by default, see scanner.Buffer

	// return false if end of the input or error
	for scanner.Scan() {

		ucl := strings.ToUpper(scanner.Text())

		fmt.Println(ucl)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
