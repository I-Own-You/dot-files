package main

import (
	"fmt"
	"math"
)

// interfaces are named collections for method signatures and (type generics (another topic later))

// here is how you can define a basic interface of geomtry shape, interface define a shape of a method
type Geometry interface {
	area() float64
	perim() float64
}

type rect struct {
	width, height float64
}
type circle struct {
	radius float64
}

// implementing an interface means implementing all its methods
func (r rect) area() float64 {
	return r.width * r.height
}
func (r rect) perim() float64 {
	return 2*r.width + 2*r.height
}

func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}
func (c circle) perim() float64 {
	return 2 * math.Pi * c.radius
}

// here, its a general interface that can call any method from any struct that implements it
func measure(g Geometry) {
	fmt.Println(g)
	// an interface value holds a (concrete type, value) pair, calls go to the concrete method
	fmt.Println(g.area())
	fmt.Println(g.perim())
}

func StructureWithMethodsAndInterfaces() {
	r := rect{width: 3, height: 4}
	c := circle{radius: 5}

	// you can call the measure() function with different structs, the main poin to be considered is that,
	// each struct must define all interface methods.
	measure(r)
	measure(c)

	// you can also have anonymous interfaces as parameters / return values / assigned to variables.
	//
	// METHOD SETS (important):
	//   a value T has only the methods with value receivers,
	//   a pointer *T has both value and pointer receiver methods.
	// so if age() has a pointer receiver, only the pointer satisfies interface{ age() int }:
	//
	// type example struct{}
	// func (r *example) age() int { return 2 }
	// func alo() interface{ age() int } {
	// 	return &example{} // returning example{} would not compile
	// }

	nilInterfaceTrap()

	// you can also have a slice of type interface with structs in it
	// Geometry(rect{5,10}) is done automatically, when placing values of Geomtry type interface,
	// but its working only because the values in []Geomtry interface slice do implement this interface,
	// if you remove the methods from either rect or circle, it will throw an error.
	var figures = []Geometry{rect{5, 10}, circle{3}, rect{}, circle{}}
	for _, figure := range figures {
		someValue := figure.area() + figure.perim()
		fmt.Printf("someValue: %v\n", someValue)
	}

	// an empty interface is implemented by all types
	// the actual value is converted for us by go to become an interface.
	// the interface points to 2 things:
	// 1. the type
	// 2. the actual data
	//
	// func DoSomething(v interface{}) {
	// 	fmt.Printf("v: %v\n", v) // 2
	// }
	// DoSomething(2)

	// in case with []interface{} there is less flexibility
	//
	// this would not work because the type []interface{} wont convert it for you
	//
	// func PrintAll(vals []interface{}) {
	// 	for _, val := range vals {
	// 		fmt.Println(val)
	// 	}
	// }
	// names := []string{"stanley", "david", "oscar"}
	// PrintAll(names) // error
	//
	// so you would need to convert it specifically
	//
	// vals := make([]interface{}, len(names))
	// for i, v := range names {
	// 	vals[i] = v
	// }
	// PrintAll(vals)
}

type A interface {
	alo()
}

// this way you also can embed interfaces,
// here B interface consists of kek() and also alo() because of A interface.
// any function that will require parameter of type B will need to implement,
// both B and A, alo() + kek()
type B interface {
	kek()
	A
}

// tips:
// /	1. an interface is nil only if BOTH its type and value are nil.
// /	2. a nil pointer stored in an interface is NOT a nil interface.
// /	3. same thing when returning a nil *MyError as error, so return a plain nil.
func nilInterfaceTrap() {
	var r *rect // nil pointer
	var g Geometry = r
	fmt.Println(r == nil, g == nil) // true false
}

// 4. compile time check that a type implements an interface
var (
	_ Geometry = rect{}
	_ Geometry = circle{}
)
