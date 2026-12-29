package main

import "fmt"

// recover() only works for panics in the SAME goroutine.
// recover() can handle the panic and return the program to normal execution again

// this function panics
func willPanic() {
	panic("a problem")
	// you could define here a defer + recover and it would be handled here,
	// but the function will still exit.
}

func recoverr() {

	// 1. recover() must be called inside a deferred function(otherwise nothing happens), be it anonymous or not.
	// 2. when the programm panics, defer is activated and recover() handles the panic.
	// 3. if recover() is called outside defered function or no panic happened it return nil.
	defer func() {
		if r := recover(); r != nil {

			fmt.Println("Recovered. Error:\n", r)
		}
	}()

	// here program panics, defered function activates because recoverr() finished with a panic,
	// recover() handles, in this case prints something, then program ends
	willPanic()

	// wont reach, because the panic happened inside main because of willPanic()
	fmt.Println("After mayPanic()")
}
