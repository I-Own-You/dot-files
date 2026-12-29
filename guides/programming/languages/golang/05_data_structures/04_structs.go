package main

import "fmt"

// struct - typed collection of fields, its useful for grouping data to form a record

type person struct {
	// in memory, a struct is a contiguous block holding its fields in the declared order.
	// on 64 bit: name (string header: pointer + length) = 16 bytes, age = 8 bytes, total 24.
	name string // field
	age  int    // field
	//
	// alignment - each field starts at an address that is a multiple of its alignment,
	// the gaps are filled with padding, and Go does NOT reorder fields for you:
	//
	//   doesItPass  bool     1 byte + 7 padding
	//   overallRoad float64  8 bytes
	//   truckRoad   int32    4 bytes + 4 padding   total => 24 bytes
	//
	// ordering from largest to smallest:
	//
	//   overallRoad float64  8 bytes
	//   truckRoad   int32    4 bytes
	//   doesItPass  bool     1 byte + 3 padding    total => 16 bytes
	//
	// check with unsafe.Sizeof. only matters when you have huge amounts of these.
}

// constructs a new person with name, age fields
// its also called *constructor function*
// constructor usually has new/New name, not newStructName
func newPerson(name string) *person {

	p := person{name: name}
	p.age = 42
	return &p // its ok to return pointers to local variables in go because the garbage collector will track it,
	//           without deallocation the memory until the data is no longer referenced
}

func StructDataStructure() {
	// zero value of a struct: every field is zeroed (3 ways to write the same thing)
	var myV person
	fmt.Printf("myVVV: %v\n", myV)

	var myVV = person{}
	fmt.Printf("myVVV: %v\n", myVV)

	myVVV := person{}
	fmt.Printf("myVVV: %v\n", myVVV)

	// struct{} takes 0 bytes, even 5 of them. thats why map[K]struct{} and chan struct{}
	// are used for sets and signals
	myVVVV := [5]struct{}{}
	fmt.Printf("myVVVV: %v\n", myVVVV)

	// a struct literal used directly, without storing it in a variable
	fmt.Println(person{"Bob", 20})
	// without field names you must follow the declared order, so this is invalid
	// fmt.Println(person{20, "Bob"})

	// you can also explicitly name the fields in any order, so not following the original struct sequence order
	fmt.Println(person{age: 30, name: "Alice"}) // the printing of a structs also follows struct sequence order

	// omitted fields will be zeroed within its type, age is int, so age = 0
	fmt.Println(person{name: "Fred"})

	// this way you can yield a pointer(address memory) to the struct
	fmt.Println(&person{name: "Ann", age: 40})

	// creation of a person through a constructor function which takes a name argument
	fmt.Println(newPerson("Jon"))

	// this way you can assign a person struct to a variable
	s := person{name: "Sean", age: 50}
	// this way you access its fields
	fmt.Println(s.name)

	// you can also assign a struct pointer to a variable and use it, the pointer is dereferenced automatically,
	// meaing you can access the struct fields without using the (*s).fieldName syntax
	sp := &s
	var _ *person = &s  // same as above but more explicit
	fmt.Println(sp.age) // no need for (*sp).age, but you can use it if you want

	// when referenced through memory, the s also changes because the sp hold a pointer to s
	// if it would be sp := s, sp would hove a copy of struct s, so different memory would mean they cant,
	// change each other, but if struct has a pointer field, the pointer fields will have a pointer copy,
	// so you can mutate data among all structs that are related.
	sp.age = 51
	fmt.Println(sp.age)

	// if a struct type is only used for a single value, we don’t have to give it a name.
	// the value can have an anonymous struct type.
	//
	// also, you cant assign between two different NAMED struct types even if they are identical, but:
	// 			1. you can if you convert them like struct1(struct2)
	// 			2. an anonymous struct with identical fields is assignable without conversion
	dog := struct {
		name   string
		isGood bool
	}{
		"Rex",
		true,
	}
	fmt.Println(dog)
}
