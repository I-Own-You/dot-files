package main

import (
	"cmp"
	"fmt"
	"slices"
)

// a generic type, when you use it, you must instantiate it
type myGenericType[K comparable, V any] map[K]V

// error, type parameters cant be used as type for a type itself
// type genericType[A any] A // A in our case is the "type parameter"

// generic type aliasess, both types are the same now
type aliasMyGenericType[K comparable, V any] = myGenericType[K, V]

// type aliases are also a way to re-export types from other packages during refactors
// (illustration only, these packages don't exist):
//
// type TFromDiffPkg = somePkg.TypeName
// type MapFromDiffPkg[K comparable, V any] = someOtherPkg.MapTypeGeneric[K, V]

// a function with generic type
// this is also a union called a type constainnt, only int/float32/float64 are allowed
func GenericMin[T int | float32 | float64](x, y T) T {
	if x < y {
		return x
	}
	return y
}

// interface{} and "any" are the same thing, any was introduced later, its basically an alias for interface{}

func main() {

	// here, GenericMin[int], is called instantiation, the compiler substitute the functioins type with int,
	// and then it checks if values received are compatible with it, if not -> error.
	x := GenericMin[int](2, 5)
	fmt.Printf("x: %v\n", x)

	// you can also drop the type here, in most cases the compiler will infer the type from type parameter of the,
	// arguments. a type parameter that appears only in the return type cant be inferred.
	y := GenericMin(2, 5)
	fmt.Printf("y: %v\n", y)

	// same process as above, and stores the function in fmin, you cant have only GenericMin without type,
	// because a generic function value must be instantiated before you can store it, it wont work by calling,
	// the function later with some types.
	fmin := GenericMin[float64]
	m := fmin(2.71, 3.14)
	fmt.Printf("m: %v\n", m)

	fmt.Println(Largest([]string{"a", "c", "b"}))
	fmt.Println(Box{7}.Format("box #"))
}

// generic types can be used on complex types
type Tree[T any] struct {
	left, right *Tree[T]
	value       T
}

// here is the usage of generic struct type variable of t *Tree[T] and return type *Tree[T]
func (t *Tree[T]) Lookup(x T) *Tree[T] {
	return nil // lacks implementation, for purpose of docs
}

// here is a variable of generic struct type
var stringTree Tree[string]

// here is a union of types constructed with interface
// also called: type constraint
type Number interface {
	int8 | int32 | ~string
	// ~string means that any type which underlying type is string,
	// so any custom types, like "type myString string" will also pass.
	// but ~ can be used only in type sets(union)
}

// you can also inline interface types constraint
func myFunc[S interface{ ~[]E }, E interface{}](s S, nr E) {}

// you can also shorten the syntax S ~[]E
func myFuncShorter[S ~[]E, E interface{}](s S, nr E) {}

// you can also shorten more, to the final idiomatic form, any is an alias for interface{}
func myFuncShorterMore[S ~[]E, E any](s S, nr E) {}

// here we have an example which will show why sometimes its good to have a compiler constraint on types
func Scale[E int8 | int32](s []E, c E) []E {
	r := make([]E, len(s))
	for i, v := range s {
		r[i] = v * c
	}
	return r
}

type Point []int32

func (p Point) String() string { return "" }

func ScaleAndPrint(p Point) {
	r := Scale(p, 2)
	// here, r is of type []int32, just a slice without methods, so this does not compile:
	// fmt.Println(r.String())
	fmt.Println(r)

	newR := newScale(p, 2)
	fmt.Println(newR.String())
}

func newScale[S ~[]E, E int8 | int32](s S, c E) S {
	// now, it will work, because the compiler infers the type of all E underlying types, so Point type will be,
	// assumed as S, which underlying type is []int32, and it works.
	r := make(S, len(s))
	for i, v := range s {
		r[i] = v * c
	}
	return r
}

// here is a combination of a type and a method in a interface, it means it must be that type and also implement,
// all its methods to be of this interfacee type.
type myInterface interface {
	myStruct
	A()
}

// only myStruct implement myInterface because it has A() and most important it satisfies the type myStruct,
// where myStruct2 is distinct type, so doesnt satisfy.
type myStruct struct{}
type myStruct2 struct{}

func (ms myStruct) A()  {} // implements myInterface
func (ms myStruct2) A() {} // doesnt implement myInterface

// also an example with primitive type in interface
type myInterface2 interface {
	~int32 // if you here would omit the ~, it meant the interface would be implemented only by a int32 with
	B()    // method B(), but int32 is a primitive so it wont be implemented by anything, which leads to
	//        impossible interface
}

type myStruct3 int32

func (ms myStruct3) B() {}

// generic interface
type Adder[T any] interface {
	Add(T) T
}

func Sum[T Adder[T]](a, b T) T {
	return a.Add(b)
}

type AA int

func (a AA) Add(b AA) AA {
	return a + b
}

// the standard library already has what you usually need:
//
//	cmp.Ordered   constraint for everything that supports < >
//	min, max      built-ins since Go 1.21 (no need for your own GenericMin)
func Largest[T cmp.Ordered](s []T) (largest T, ok bool) {
	if len(s) == 0 {
		return largest, false
	}
	return slices.Max(s), true
}

// since Go 1.27 methods can declare their own type parameters.
// (such methods cannot satisfy interface methods)
type Box struct{ v int }

func (b Box) Format[P ~string](prefix P) string {
	return fmt.Sprintf("%s%d", prefix, b.v)
}

// interface methods cant have generic type parameters which, why ?
//		because go doesnt know which version should it compile for a specific method since
//		it could be "any", but the type which invokes the method could change, how go should
//		decide if the method will be invoked only with Get[int] or Get[string], .etc ? its
//		a problem, go would need to compile code for every version.
//
//		but wait, Get[int8 | int32] should not be a problem and compiler have to compile only int8/in32
//		version of methods, right ? yes, but it means compiler will have "rules" what it can work with
//		which means adding complexity to the language, so go team just dropped such a feature
//
// type Bad interface { Get[T any]() T }
