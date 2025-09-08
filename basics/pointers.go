package main

import "fmt"

func main() {

	// 	What is a Pointer?
	// A pointer holds the memory address of a value.
	// Declared with *T (pointer to type T).

	// Getting an Address (&)
	x := 10
	fmt.Println("x:", x)
	fmt.Println("Address of x:", &x) // prints memory addres

	//Declaring the pointer
	var p *int     // pointer to int (nil by default)
	fmt.Println(p) // nil

	new := 42
	p = &new // p now holds the address of x
	fmt.Println("Pointer p:", p)
	fmt.Println("Value at address p:", *p) // dereferencing

	//Dereferencing (*)
	// Use * to access the value at an address.
	derefer := 420
	point := &derefer
	fmt.Println(*point) // 420 (value stored at address)

	*point = 100                    // modify value via pointer
	fmt.Println("derefer", derefer) // 100 (x changed!)
	changeValue := 120
	change(&changeValue)
	 fmt.Println("changeValue fun",changeValue) // 130
}

//Pointers with Functions

//Pointers allow functions to modify caller variables.
func change(val *int) {
	*val = *val + 10
}
