package main

// usually in a real world code you will handle the error or return it and handle, not panic
func check(e error) {
	if e != nil {
		panic(e)
	}
}
