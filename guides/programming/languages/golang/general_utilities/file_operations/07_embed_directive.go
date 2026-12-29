package main

import (
	"embed"
)

// go can embed a file into a (string / byte / embed.FS variable type) at compile time with embed directive

//go:embed a.txt
var fileString string

//go:embed a.txt
var fileByte []byte

//go:embed folder/*.hash
var folder embed.FS

func EmbedDirective() {

	print(fileString)
	print(string(fileByte))

	content1, _ := folder.ReadFile("folder/file1.hash")
	print(string(content1))

	content2, _ := folder.ReadFile("folder/file2.hash")
	print(string(content2))
}

// more details - https://pkg.go.dev/embed
