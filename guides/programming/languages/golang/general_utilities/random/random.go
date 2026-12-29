package main

import (
	"fmt"
	"math/rand/v2"
)

// go provides a random package to work with random values

// math/rand is NOT for secrets (tokens, passwords), use crypto/rand (rand.Text()) for those.

func main() {

	fmt.Print(rand.IntN(100), ",")
	fmt.Print(rand.IntN(100))
	fmt.Println()

	fmt.Println(rand.Float64())

	fmt.Print((rand.Float64()*5)+5, ",")
	fmt.Print((rand.Float64() * 5) + 5)

	fmt.Println()

	// in case you want lower level, there are a lot of other things
	s2 := rand.NewPCG(42, 1024)
	r2 := rand.New(s2)
	fmt.Print(r2.IntN(100), ",")
	fmt.Print(r2.IntN(100))
	fmt.Println()
}
