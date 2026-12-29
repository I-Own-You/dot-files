package main

import (
	"errors"
	"fmt"
)

type myError struct {
	something string
	err       error // you could even have error field which would hold another error when myError initialized
}

func (e *myError) Error() string {
	// return e.something + " " + e.err.Error() // its bad, because err field could be nil, so go will panic
	if e.err != nil { // good, we check that the error exists
		return e.something + " " + e.err.Error()
	}
	return e.something
}

// Unwrap lets errors.Is and errors.As walk the chain down to the wrapped error
func (e *myError) Unwrap() error { return e.err }

type argError struct {
	arg     int
	message string
}

// you can have custom types as errors by implementing the Error() method
func (e *argError) Error() string {
	return fmt.Sprintf("%d - %s", e.arg, e.message)
}

func ff(arg int) (int, error) {
	if arg == 42 {

		return -1, &argError{arg, "can't work with it"}
	}
	return arg + 3, nil
}

func CustomErrors() {

	_, err := ff(42)
	// errors.As finds the first error in the chain that matches the target type.
	// the target must be a non-nil POINTER to the variable: errors.As(err, &ae).
	// passing ae itself (a nil pointer) panics.
	var ae *argError
	if errors.As(err, &ae) {
		// since Go 1.26 there is a generic, type safe version:
		//
		//	if ae, ok := errors.AsType[*argError](err); ok { ... }
		fmt.Println(ae.arg)
		fmt.Println(ae.message)
	} else {
		fmt.Println("err doesn't match argError")
	}
}

// you can also have your Error type and implement all those methods from errors.Is, errors.As, .etc,
// and go will use your implementation and not the builtin

// errors.Join(err1, err2) combines several errors, errors.Is/As check all of them.
