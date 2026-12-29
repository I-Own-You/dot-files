package main

import "fmt"

// enum is a type with fixed number of possible values,
// go itself doesnt have the *enum*, but you can implement it.

type ServerState int // this is our enum *abstract*

// 1. iota only works inside const blocks, its value is the index of the line in the block (0, 1, 2...)
// 2. a line without "= value" repeats the previous type and expression, thats why iota counts up
// 3. the first line must have a value
// 4. without iota, repeating lines just repeat the same value
const (
	StateIdle      ServerState = iota // iota is a special keyword of type untyped int(constant), 0
	StateConnected                    // enums field with value 1
	StateError                        // enums field with value 2
	StateRetrying                     // enums field with value 3
)

// tip:
//		1. start with "iota + 1" so a forgotten, zero value(which is not desired) is detectable
// 		2. (or an Unknown member), so 0 state is intentional:
// 															 type Status int
// 															 const (
// 															     Unknown Status = iota
// 															     Pending
// 															     Running
// 															     Completed
// 															 )

// here we assign the consts to a map of ServerState key, string value
var stateName = map[ServerState]string{
	StateIdle:      "idle",
	StateConnected: "connected",
	StateError:     "error",
	StateRetrying:  "retrying",
}

// its often called a method that implements the Stringer interface.
// Stringer interface is defined by implementing the String() method
// which basically gives you a possibility to, print the values in a certain way,
// like default printable value for println, printf, .etc
func (ss ServerState) String() string {
	if name, ok := stateName[ss]; ok {
		return name
	}
	return fmt.Sprintf("ServerState(%d)", int(ss))
}

func EnumsDataStructure() {
	ns := transition(StateIdle)
	fmt.Println(ns)

	ns2 := transition(ns)
	fmt.Println(ns2)

	fmt.Printf("stateName: %v\n", stateName)
}

func transition(s ServerState) ServerState {
	switch s {
	case StateIdle:
		return StateConnected
	case StateConnected, StateRetrying:
		return StateIdle
	case StateError:
		return StateError
	default:
		panic(fmt.Errorf("unknown state: %s", s))
	}
}
