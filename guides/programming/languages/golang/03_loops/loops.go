package main

import "fmt"

func main() {

	// for is the only looping construct in go

	// classic for loop with initializer, condition, after
	for j := 0; j < 3; j++ {
		fmt.Println(j)
	}
	// same as above (this is actually preferred)
	// 												for j := range 3 {
	// 													fmt.Println(j)
	// 												}

	// you can have more than one variable, but the post statement(last one) is a single statement,
	// so "i++, j++" is not allowed, use "i, j = i+1, j+1".
	for i, j := 0, 1; j < 3; i, j = i+1, j+1 {
		fmt.Println(j)
	}

	// for with a condition, like while with condition
	i := 1
	for i <= 3 { // same as for ; i <= 3 ;
		fmt.Println(i)
		i = i + 1
	}

	// for like an infinity while until you break/return
	for {
		fmt.Println("loop")
		break
	}

	// for using a range of something, loop over something N times
	// break/continue also works in for loops
	for n := range 6 {
		if n%2 == 0 {
			continue
		} else {
			fmt.Println(n)
			break
		}
	}

	// you can also use range to iterate over builtin structures, here is an array,
	nums := [3]int{2, 3, 4}
	// we can specify 2 variables instead of one, first is the index, second the value (depends on data type)
	for index, value := range nums {
		fmt.Printf("index: %d, value: %d.", index, value)
	}
	// same as above using array literal
	for index, value := range [3]int{2, 3, 4} {
		fmt.Printf("index: %d, value: %d.", index, value)
	}
	// slices will also work(discussed later)

	// iterating over map you have both key,value pair from range
	kvs := map[string]string{"a": "apple", "b": "banana"}
	// when ranging over map, the first variable is the key, not index, the second is the value of a key,
	// omitting the second value will get you only the key
	for k, v := range kvs {
		fmt.Printf("%s -> %s\n", k, v)
	}

	// you can also iterate over a string, i = index where the character starts, c = the rune (not a byte);
	// a string is a read only sequence of bytes, if here would be some symbols that are outside ascii, like unicode,
	// range can handle those and the index might be different, like +2 or +3 because some symbols can span 2-4 bytes.
	for i, c := range "go" {
		fmt.Println("i=", i, "c=", c) // 0 103, 1 111
	}

	// here 'g' will be the number version of 'g' because the '{symbol}' which is a rune which is an alias for
	// int32, which is itself a number
	for c := range 'g' {
		fmt.Println(c) // 0, 1, 2 ... 102
	}

	labeledLoop()
}

// labels let break/continue act on an outer loop.
func labeledLoop() {
outer: // this is a label
	for i := range 3 {
		for j := range 3 {
			if j == 2 {
				continue outer // next i
			}
			if i == 2 {
				break outer // leaves both loops
			}
			fmt.Println(i, j)
		}
	}
}
