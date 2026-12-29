package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// go provides packages to work with files, mainly its os package and other helpers for it

func ReadingFiles() {

	// a sample file, so the example runs on any machine
	path := filepath.Join(os.TempDir(), "aloha.txt")
	check(os.WriteFile(path, []byte("hello go guide, this is a sample file\n"), 0o644))

	// read whole files content into memory, content is returned
	dat, err := os.ReadFile(path)
	check(err)
	fmt.Print(string(dat))

	// open file for reading, any other actioins instead of reading wont work.
	// returns either pointer to file or nil with an error
	f, err := os.Open(path)
	check(err)
	defer f.Close() // you should always close files to release resources

	b1 := make([]byte, 5) // create a slice of bytes where data will be written to
	n1, err := f.Read(b1) // reads len(b1) bytes, store them in b1, returns how many bytes were read
	check(err)
	fmt.Printf("%d bytes: %s\n", n1, string(b1[:n1]))

	// seek to specific location in a file and read/write from there, here is from the start
	o2, err := f.Seek(6, io.SeekStart)
	check(err)
	b2 := make([]byte, 2)
	n2, err := f.Read(b2)
	check(err)
	fmt.Printf("%d bytes @ %d: ", n2, o2)
	fmt.Printf("%v\n", string(b2[:n2]))

	// seek a position relative to the current position
	_, err = f.Seek(4, io.SeekCurrent)
	check(err)

	// seek a position starting from the end
	_, err = f.Seek(-10, io.SeekEnd)
	check(err)

	o3, err := f.Seek(6, io.SeekStart)
	check(err)
	b3 := make([]byte, 2)
	n3, err := io.ReadAtLeast(f, b3, 2) // io package has some features thats easier to handle files
	check(err)
	fmt.Printf("%d bytes @ %d: %s\n", n3, o3, string(b3))

	_, err = f.Seek(0, io.SeekStart)
	check(err)

	// 1. bufio package provides some useful methods for working with files and optimizations.
	// 2. bufio.reader is more efficient because under the hood it loads 4kb of data into,
	//    memory buffer where the data is taken instead of making multiple system calls.
	// 3. it operates a lot faster by working with memory buffer that has data, instead,
	//    of making multiple system calls which needs kernel level rights.
	// 4. the 4kb loader can be changed aswell.
	r4 := bufio.NewReader(f)
	b4, err := r4.Peek(5)
	check(err)
	fmt.Printf("5 bytes: %s\n", string(b4))

}
