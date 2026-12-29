package main

import "fmt"

// here, ival takes a copy of the value,
// and not the memory address variable itself(if a variable has been passed)
func zeroval(ival int) {
	ival = 0
}

// here, iptr holds a pointer to the variable passed, so it can access and modify it
func zeroptr(iptr *int) {
	*iptr = 0
}

func appendOne(s []int)  { _ = append(s, 1) }
func appendPtr(s *[]int) { *s = append(*s, 1) }
func setFirst(s []int)   { s[0] = 100 }

func main() {
	nums := []int{0}
	appendOne(nums)
	fmt.Println(nums) // [0]
	appendPtr(&nums)
	setFirst(nums)
	fmt.Println(nums) // [100 1]

	// since Go 1.26 new() also accepts a value
	p := new(42) // pointer to an initialized int
	fmt.Println(*p)

	// go supports pointers that let you pass references to values and records(struct field values)

	i := 1
	fmt.Println("initial:", i) // 1

	// here, only a copy of the value is sent, not the variable address
	zeroval(i)
	fmt.Println("zeroval:", i) // 1

	// here, because of the &, the memory address of the variable is sent, so it will be modified
	zeroptr(&i)
	fmt.Println("zeroptr:", i) // 0

	fmt.Println("pointer:", &i) // some address

	// ptrI holds a references of memory address of variable i
	var ptrI *int = &i
	fmt.Printf("value of variable i: %v\n", i)
	fmt.Printf("value of variable ptrI: %v\n", *ptrI)
}

// EVERYTHING in go is passed by value. what differs is what the value contains:
//
//   map, channel, func:  a pointer to the runtime data => changes are visible to the caller
//   slice:               a header (pointer, len, cap)  => element changes are visible,
//                        append is NOT (the caller keeps its old len), return the new slice
//   interface:           a (type, data pointer) pair
//   array, struct:       the whole thing is copied. pointer fields inside still point
//                        to the same data, so writing through them is visible
//
//	 pointer themselves are passed by a copy of them which point to the underlying data
//
// to change the callers variable itself, pass a pointer to it.
