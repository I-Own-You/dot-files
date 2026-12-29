package main

import (
	"fmt"
	"time"
)

func SwitchCondition() {
	// case values can be any value, constants are not mandatory

	i := 2
	fmt.Print("Write ", i, " as ")
	switch i {
	// the type of case expressions must be the same type as the value type passed to switch
	case 1:
		fmt.Println("one")
		// fallthrough // this is a special keyword that lets you fallthrough to the next case
		//                because in go, only the first matching case runs, then the switch ends inside a case.
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	}

	switch time.Now().Weekday() {
	// 1. you can have multiple case expressions which it will choose from
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend")
	case 2: // time.Tuesday(), it works because the type we passed into switch is "time.Weekday", this is an alias
		//	   to "int", so "2" here is casted into time.Weekday since "2" is a constant which has "untyped type"
		//	   until the type is specified
		println("dfsdf")
	default:
		fmt.Println("It's a weekday")
	}

	t := time.Now()
	// 1. switch without a value defaults to switch true {...}, case values type should be bool, since "switch true"
	switch {
	case t.Hour() < 12:
		fmt.Println("It's before noon")
	default:
		fmt.Println("It's after noon")
	}

	// a type switch, it compares the type instead of the value
	whatAmI := func(i interface{}) {
		// inside each case, t already has that case's concrete type
		switch t := i.(type) {
		case bool:
			fmt.Println("I'm a bool", t) // bool
			fmt.Printf("t: %T\n", t)     // bool
			fmt.Printf("t: %v\n", t)     // true
		case int:
			fmt.Println("I'm an int")
			fmt.Printf("t: %T\n", t)   // will print the type, int
			fmt.Printf("t: %v\n", t*2) // so here will be the value, not the type
			fmt.Println(t)             // the value again
		default:
			fmt.Printf("Don't know type %T\n", t)
		}
	}
	whatAmI(true)
	whatAmI(1)
	whatAmI("hey")
}
