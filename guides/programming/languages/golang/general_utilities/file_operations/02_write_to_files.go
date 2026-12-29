package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

// you can also write to files

func WriteToFiles() {

	path := filepath.Join(os.TempDir(), "aloha.txt")

	d1 := []byte("hello\ngo\n")
	err := os.WriteFile(path, d1, 0644)
	check(err)

	f, err := os.Create(path) // os.Create truncates: the content written above is replaced
	check(err)

	defer f.Close()

	d2 := []byte{115, 111, 109, 101, 10}
	fmt.Printf("d2: %s\n", d2)
	n2, err := f.Write(d2)
	check(err)
	fmt.Printf("wrote %d bytes\n", n2)

	n3, err := f.WriteString("writes\n")
	check(err)
	fmt.Printf("wrote %d bytes\n", n3)

	// when data is written to a file,
	// the OS often keeps data in memory for performance reason and update it when it thinks,
	// its the best(it writes fast but sometimes not instatntly).
	//
	// .Sync() method ensures the data from OS in memory buffer is written on the disk,
	// from the memory(flushes), it also impacts performance,
	// so its a trade off when working with critical resources like db operations, logs, .etc
	//
	// f.Close() does NOT guarantee the data is on disk, only Sync does.
	// for files you write, check the error from Close too
	check(f.Sync())

	// 1. bufio package provides some useful methods for working with files and optimizations.
	// 2. bufio.writer is more efficient because under the hood it stores chunks of data in memory
	//	  to make a one write call instead of multiple system calls (memory buffer is 4kb as reader is)
	// 3. so it operates a lot faster by working with memory buffer that has data, insted,
	//    of making multiple system calls which needs kernel level.
	// 4. the 4kb loader can be changed also
	w := bufio.NewWriter(f)
	n4, err := w.WriteString("buffered\n")
	check(err)
	fmt.Printf("wrote %d bytes\n", n4)

	// similar to f.Sync(), same purposes
	check(w.Flush()) // forget this and the buffered data is lost
}
