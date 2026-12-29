package main

// when your code imports packages contained in other modules/packages,
// you manage those dependencies through your codes own module.
//
// module is defined by a go.mod file that tracks the modules that provide those packages/modules.
// that go.mod file stays with your code, including in your source code repository.
//
// in actual development,
// the module path will typically be the repository location where your source code will be kept.
// for example, the module path might be github.com/mymodule.
//
// if you plan to publish your module for others to use,
// the module path must be a location from which Go tools can download your module.
// more info -> https://go.dev/doc/modules/managing-dependencies#naming_module
//
// this is how you would initialize your module: [go mod init {name}] ->  go mod init example/hello
//
// modules in go are separate identities,
// so you cannot import modules in each other if they are not published,
// but you can define them in go.mod manually with the [replace] directive or [go mod edit] command
// and then you will be able to import them.

import (
	"fmt"

	// here, rsc.io is a module, quote is a package provided by module
	// this module by default wont work because you need to download it, you can do it with [go mod tidy]
	"rsc.io/quote"

	// "modules/example" is the module in our folder, "myPkg" is a folder witch contains "myPkg" package
	"modules/example/myPkg"

	// 1. "submodule/example" is a module inside "module_example" folder
	// 2. "utils" is a package from the "submodule/example" module
	// 3. "utils" can be changed to other name and be used as is
	// 4. we cannot remove the package name itself since the compiler will either:
	//			1. add the package name in front of the path
	//			2. remove the declartion entirely
	utils "submodule/example"

	// 1. "submodule/example" module
	// 2. "myPkgg" folder inside "submodule/example" module
	// 3. myPkg2 package name since myPkgg folder has a package named myPkg, but above we already
	//	  imported such a package so we need another name, which we chose to be MyPkg2, you cannot import same names
	myPkg2 "submodule/example/myPkgg"
)

func main() {
	fmt.Println(quote.Go())
	myPkg2.AB()
	utils.CallMe()

	a := myPkg.AC()
	fmt.Printf("a: %v\n", a)
}
