package main

import (
	"fmt"
	"math"

	// local packages are imported as "module name/folder", the module name is in go.mod.
	//
	// relative imports like "./aloha" dont work with modules.
	//
	// if the folder is named aloha but the package inside is aloha1,
	// you would write: aloha1 "exportednames/aloha"
	"exportednames/aloha"
)

// 1. in go, a name is exported if it starts with a capital letter, Ana -> exported, ana -> not exported.
// 2. when importing a package you can refer to only exported names.
//
// these rules aplies only to outside packages, not the same package, so if you are in the same package,
// every name is visible, even though they could be in different files.

func main() {
	fmt.Println(aloha.A) // its capital letter so it can be accessed
	// fmt.Println(math.pi) // error
	fmt.Println(math.Pi) // no error
}
