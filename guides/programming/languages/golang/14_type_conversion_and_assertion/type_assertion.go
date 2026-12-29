package main

import (
	"fmt"
)

// type assertion provides access to an interfaces value, it only works on interface values

var S string = "hello"

func TypeAssertion() {

	// go has a way to retrieve data from an interface, usually called (type assertion)
	//
	someData := any(5) // var a any = 5 is the same thing

	// 1. how it works, someData interface is tested to hold an "int" type value,
	//    and if it does, it retrieves the data and assigns it to the left variable
	// 1.1 there is a problem, if someData interface doesnt hold "int", go will panic
	takeData := someData.(int)
	fmt.Println(takeData)

	// someData clearly doesnt store an "int" value now, it stores a "string" value now
	someData = "a"

	// doesItStoreInt variable is a bool type value which receives:
	//	   1. true  - if someData stores an int, takeData gets the value and type
	//	   2. false - if someData do not store int, takeData gets a default value of the type
	//			      tested on which is "int" from .(int)
	takeData, doesItStoreInt := someData.(int)
	fmt.Println(takeData, doesItStoreInt)
	// be aware of the fact that "takeData" was previously assigned to a type and value,
	// so even if you do here someData.(string) its an error since "takeData" is of type int now

	// go has a special rule, if something untyped gets assigned to something typed, you either:
	//
	//  1. convert it to that type
	//  2. underlying types must coincide
	//
	type F func(int) int
	// this is allowed, both F and a underlying type are the same
	var a F = a
	fmt.Println(a(1))
}

func a(int) int {
	return 2
}
