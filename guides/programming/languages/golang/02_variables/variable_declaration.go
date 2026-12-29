package main

import "fmt"

// var declarations are typyically used for variables which need to be initialized with default value of its type
// := declarations are typically used for variables that have explicit values defined

// variable outside functions are also called global, they live during the entire program execution
var a, b = 1, true
var c, d int = 3, 4

var (
	a1 int
	a2 int8 = 2
	a3      = 3
)

func example1() {
	fmt.Printf("a: %v\n", a) // 1
}

func example2() {
	var a = 1000             // you can shadow the global variable
	fmt.Printf("a: %v\n", a) // 1000
}

func VariableDeclaration() {
	var (
		a10 int
		a12 int = 2
		a13     = 0
	)
	fmt.Printf("a10: %v\n", a10)
	fmt.Printf("a12: %v\n", a12)
	fmt.Printf("a13: %v\n", a13)

	// even though there is a variable defined with the same name in global scope,
	// you can shadow it by defining new one in local scope, a := "initial" would work as well
	var a = "initial" // type is inferred from value
	fmt.Println(a)

	var b, c int = 1, 2 // type is declared
	fmt.Println(b, c)

	var d = true
	fmt.Println(d)

	var e int // variables without values are zero-valued of each of its type, int = 0, bool = false, .etc
	fmt.Println(e)

	// shorthand for declaring+initializing a variable, type is inferred, this syntax can be used only in functions
	f := "apple"
	// exactly the same as above, just written the long way: the untyped constant "apple"
	// defaults to string. use the long form when you want a non default type: var x int64 = 1
	var fCopy string = "apple"
	fmt.Println(f)
	fmt.Println(fCopy)
}
