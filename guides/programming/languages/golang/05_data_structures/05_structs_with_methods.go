package main

import (
	"fmt"
	"time"
)

type rectangle struct {
	width, height int
}

// this will automatically assign methods for rectangle struct, because this function has:
// 1. no traditional name: func (r rect)
// 2. has a receiver (r rect) or (r *rect) // this is the main point, it must have a receiver to become a mehtod
// 3. name after the enclosed receiver: area()
func (r rectangle) area() int {
	return r.width * r.height
}

func (r rectangle) perim() int {
	return 2*r.width + 2*r.height
}

// pointer receiver: changes the original. if one method needs a pointer receiver,
// /				 idiomatic Go gives ALL methods of the type a pointer receiver.
// /				 here they are mixed on purpose only to show the difference.
func (r *rectangle) scale(n int) {
	r.width *= n
	r.height *= n
}

func (r rectangle) change() int {
	r.width = 20
	return r.width + r.height
}

// a method receiver can be empty with the struct type only as the argument, this is usually constructed
// to use against the struct itself as a static(kind of) method, can be used either by:
// /		1. rectangle{}.staticMethod()
// /		2. instance.staticMethod()
// it can take parameters, .etc
func (rectangle) staticMethod() {
	fmt.Println("hello")
}

func StructsWithMethods() {

	r := rectangle{width: 10, height: 5}
	// for pointer receivers go takes the address automatically: r.scale(2) == (&r).scale(2)
	fmt.Println("area: ", r.area())
	fmt.Println("perim:", r.perim())

	// remember go automatically dereferences the pointer, no need to use *rp,
	rp := &r
	fmt.Println("area: ", rp.area())
	fmt.Println("perim:", rp.perim()) // (*rp).perim() would be the same

	// a "method value": r.change is bound to r right here.
	// with a value receiver, r is COPIED at this moment (the copy goes to the heap only
	// if escape analysis decides the func value outlives this function).
	myFunc := r.change
	myFunc()
	fmt.Printf("r.width: %v\n", r.width) // still 10
	// with a pointer receiver the method value binds &r, so it changes the original:
	grow := r.scale
	grow(2)
	fmt.Printf("r.width: %v\n", r.width) // 20

}

// important!
// 1. methods can only be declared in the same package as the type.
// 2. to add methods to an external type:
//  										1. define your own type on top of it
//  										2. or embed it.

// 1: define your own on top
type MyTime time.Time // new type, same data inside

func (t MyTime) IsWeekend() bool {
	d := time.Time(t).Weekday() // convert back to use the original methods
	return d == time.Saturday || d == time.Sunday

	// usage
	//
	// x := MyTime(time.Now())
	// x.IsWeekend() // works
	// x.Weekday()   // does NOT compile

	// so you kind of have to conver everytime back to the original type, since methods wont work on the original
}

// 2: embed it
type MyTime2 struct {
	time.Time // a field with no name = embedded
}

func (t MyTime2) IsWeekend() bool {
	d := t.Weekday()
	return d == time.Saturday || d == time.Sunday

	// usage:
	//
	// x := MyTime{time.Now()}
	// x.IsWeekend() // works
	// x.Weekday()   // works too, borrowed from the embedded time.Time
}

// 3. dont mix value and pointer receivers on one type.
// 4. getters are fine when you need them, but no "Get" prefix: Name() and SetName(), not GetName().
