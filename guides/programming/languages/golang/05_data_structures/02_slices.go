package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
)

func SlicesDataStructure() {

	// like arrays but more powerful
	// slices are build on top of array type but with additional features
	// slice is a descriptor to the underlying array: pointer to the array, length, capacity
	// capacity counts from the first element of the slice to the end of the underlying array,
	// if append goes past it, a new bigger array is allocated

	// unitialized slices equals nil, and has length = 0
	// initial slice capacity is equal to its length, here is 0
	// a nil slice is still usable: len, range and append all work on it, only indexing panics
	var s []string
	fmt.Println("uninit:", s, s == nil, len(s) == 0)

	// you can initialize a slice with initial length, values within will be also zeroed of its type
	// make() allocates an array, and returns a slice that refers to the underyin array,
	// initial slice capacity is equal to its length, here is 3
	s = make([]string, 3)
	fmt.Println("emp:", s, "len:", len(s), "cap:", cap(s))

	// make() also accepts a third parameter which will be the capacity of the slice,
	// its mainly for optimization, so now the capacity is 10, and length 3,
	// it means when your len(array) == capacity, and append one more element,
	// the slice is reallocated and copied to a new memory address,
	// the element is appended and the capacity is increased, so be cautious
	s1 := make([]string, 3, 10) // ["", "", ""], even though the capacity is 10
	fmt.Println("emp:", s1, "len:", len(s1), "cap:", cap(s1))

	// this way you can set a value
	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	fmt.Println("set:", s)
	fmt.Println("get:", s[2])

	// returns the length of a slice
	fmt.Println("len:", len(s)) // 3

	// append() function appends a new element to a slice and returns a new slice,
	// it could be 1, 2 elements or a slice with slice_name... form.
	// if the slice has enough capacity it will be resliced to have the new elements,
	// if it doesnt, the underying array is reallocated, copied, elements/slice added and capacity increased.
	//
	// tip:
	// 		1. append() returns a new slice header, so ALWAYS assign the result.
	// 		2. if there is enough capacity, append writes into the SAME underlying array,
	// 		   so other slices sharing that array can see (or lose) elements.
	s = append(s, "d")
	s = append(s, "e", "f")
	s = append(s, s...)
	fmt.Println("apd:", s)

	// as a special case, it is legal to append a string to a byte byte_slice, like this:
	b1 := []byte{byte('h')}
	byteSlice := append(b1, "world"...)

	// []byte("hello") converts "hello" into byte slice, its also called an anonymous slice, like []int{1,2,3}
	byteSlice2 := append([]byte("hello"), "world"...)
	fmt.Printf("slice: %v\n", byteSlice)
	fmt.Printf("byte_slice1: %v\n", byteSlice2)

	c := make([]string, len(s))
	// you can copy elements from a slice into a slice, copy(to, from)
	copy(c, s)
	fmt.Println("cpy:", c)

	// copy also returns the number of elements copied.
	// copy doesnt reallocate, it rewrites the existing data with the data given,
	copy(c, s[len(s)-1:])
	fmt.Println("cpy:", c)

	s2 := "hello"
	b := make([]byte, len(s2))
	// as a special case, it also will copy bytes from a string to a slice of bytes.
	copy(b, s2)
	fmt.Printf("b: %v\n", b)

	// you can get a slice with : operator, [from(included), to(excluded)]
	// : operator also works on arrays
	l := s[2:5]
	fmt.Println("sl1:", l)

	// get a slice to(excluded), so s[0], s[1], s[2], s[3], s[4]
	l = s[:5]
	fmt.Println("sl2:", l)

	// get a slice from(included), so s[2], s[3], til last element(included)
	l = s[2:]
	fmt.Println("sl3:", l)

	// a copy of a slice, it still refers to s, its not a copy
	l1 := s[:]
	fmt.Printf("l1: %v\n", l1)
	// a slice that views an array (not a copy)
	arr1 := [3]int{1, 2, 3}
	slice1 := arr1[:]
	fmt.Printf("slice1: %v\n", slice1)

	// you can declare and initialize a slice also
	t := []string{"g", "h", "i"}
	fmt.Println("dcl:", t)

	// slices pkg contains a lot of utilities
	t2 := []string{"g", "h", "i"}
	if slices.Equal(t, t2) {
		fmt.Println("t == t2")
	}

	// creation of multi dimensional slices
	twoD := make([][]int, 3)
	for i := range 3 {
		row := make([]int, i+1)
		for j := range len(row) {
			row[j] = j
		}
		twoD[i] = row
	}
	fmt.Println("2d: ", twoD)

	d := []byte{'a', 'b', 'c', 'd'}
	// will not copy data from d slice, it will create a slice that points to d, so its efficient
	e := d[2:] // e == []byte{'c', 'd'}
	// because it points to the underlying array, modification will occur in both d and e slices
	e[1] = 'a' // e == []byte{'c', 'a'}, d == []byte{'a', 'b', 'c', 'a'}
	// but if you extend the created slice, and its capacity is surpassed,
	// it wont point anymore to the old slice
	e = append(e, 'e') // e == []byte{'c', 'a', 'e'}, d remains the same
	// now changing its elements wont reflect in the original slice,
	// because a new array was allocated and slice points to it
	e[0] = 'a' // e == []byte{'a', 'a', 'e'}, d == []byte{'a', 'b', 'c', 'a'} // 'c' remained the same

	// you can grow a slice with : operator until the capacity threshold, going beyond will cause an error
	// example: a[4] will not work, len(a) == 3, a = a[:cap(a)], len(a) == 5, a[4] will work
	a := make([]int, 3, 5) // a == [0,0,0]
	a = a[:cap(a)]         // a == [0,0,0,0,0]
	// a = a[:cap(a)+1]       // panics: slice bounds out of range

	// you can use clear function for map/slice, here for slice, it means it will make all values within
	// the length of the slice to become its zeroed type, a is []int with 5 len, so [0,0,0,0,0].
	// you can also use ranges with [number:number];
	//
	// capacity/length remains the same though.
	clear(a)

	// the "full slice expression" s[low:high:max] also limits capacity:
	// len = high - low, cap = max - low
	origS := []int{0, 1, 2, 3, 4}
	newS := origS[1:3:3]               // [1, 2], len: 2, cap: 2
	fmt.Println(&origS[1] == &newS[0]) // true, still the same array
	// this is useful: the next append on newS must reallocate, so it cannot overwrite origS[3] by accident
	newS = append(newS, 99)
	fmt.Println(origS, newS) // [0 1 2 3 4] [1 2 99]

	moreTricksAboutSlicesHere := "https://go.dev/wiki/SliceTricks"
	fmt.Println(moreTricksAboutSlicesHere)

}

var digitRegexp = regexp.MustCompile("[0-9]+")

func FindDigits(filename string) ([]byte, error) {
	b, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	// its bad: the returned slice points into b, which could be very big,
	// 			and the garbage collector cant free it while our result is alive
	return digitRegexp.Find(b), nil
}

// fix:
func CopyDigits(filename string) ([]byte, error) {
	b, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	// slices.Clone gives a new small array, so the big one can be freed
	return slices.Clone(digitRegexp.Find(b)), nil
}
