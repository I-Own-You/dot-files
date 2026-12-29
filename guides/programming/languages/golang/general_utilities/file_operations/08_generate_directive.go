package main

// there is another directive go:generate which allows you to execute commands during development which means
// before compiling, and only manually triggered.
//
// its useful for:
//  1. generating code.
//  3. generating mocks.
//  4. generating database models.
//  5. generating static assets.
//
// //go:generate go run generator.go - you put this on a line, where:
//  1. generator.go is a real file
//  2. yout type in cli - go generate .
//  3. go finds the directive and executes "go run generator.go"
//
// syntax of "go generate [path]":
//
//	. 			    - current package
//	./... 		    - current directory and all subdirectories
//	./internal/...  - all packages under internal/
//	...			    - all packages in the current module's dependency/build context

//go:generate go run ./generator/generator.go

func GenerateDirective() {

}
