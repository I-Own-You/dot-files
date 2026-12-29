package main

import (
	"fmt"
	"math"
)

// constants are defined at compile time, so they are immutable

// constant can be character, string, numeric, boolean types
// character is 'a' with ' ', but its a rune, concept defined in strings lesson
const s string = "constant"
const number = 0

func Constants() {
	fmt.Println(s)

	const (
		e  = iota // 0, iota starts at 0 in every const block and grows by 1 on each line
		e1        // 1
		e2        // 2
	)

	const a = "2"
	// const statement can be initialized everywhere a var can
	const n = 500000000

	// constant expressions perform arithmetic with arbitrary precision
	// (the compiler must support at least 256 bits for untyped integer constants).
	const d = 3e20 / n
	fmt.Println(d)

	// an untyped constant has no fixed type until it’s given one, such as by an explicit conversion.
	// this is why they have *untyped { type }* like untyped float,
	// but float isnt a valid type, float32 or float64 is, applied to all supported types for constants
	fmt.Println(int64(d))

	// a number can be given a type by using it in a context that requires one,
	// such as a variable assignment or function call.
	// For example, here math.Sin expects a float64.
	fmt.Println(math.Sin(n))
}
