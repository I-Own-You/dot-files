package main

import "fmt"

type base struct {
	num int
}

// this is a struct method
func (b base) describe() string {
	return fmt.Sprintf("base with num=%v", b.num)
}

// container embeds the base struct
type container struct {
	base
	str string
}

func EmbeddedStructure() {

	// here is the initialization process
	co := container{
		base: base{
			num: 1,
		},
		// num: 1 will do the same without explicit base: base { }
		str: "some name",
	}

	// you can access the embedded struct fields with the variable that holds the parent struct
	fmt.Printf("co={num: %v, str: %v}\n", co.num, co.str)

	// you can also use the full access method through the embedded struct
	fmt.Println("also num:", co.base.num)

	// since container embeds base, methods of base become methods of container as well, so we can access them
	fmt.Println("describe:", co.describe())

	type describer interface {
		describe() string
	}

	// 1. co embeds base
	// 3. base implements describer interface with methods inside
	// 4. base methods are co methods as well
	// 5. co implements describer interface as well
	var d describer = co
	fmt.Println("describer:", d.describe())
}

// embedding is composition, not inheritance: a container(our struct) is NOT a base(embedded struct),
// you cant pass a container where a base is expected, only co.base.
