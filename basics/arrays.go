package basic

import "fmt"

// 1. What is an Array in Go?
// An array is a fixed-size sequence of elements of the same type.
// The length is part of the type → [5]int is different from [10]int.

func main() {
	// var arrayName [size]elementtype

	var arr [3]int   // array of 3 integers
	fmt.Println(arr) // [0 0 0] (default values)
	arr[2] = 10
	fmt.Println(arr) // [0 0 10]

	//Let compiler count length
	b := [...]int{1, 2, 3, 4}

	fmt.Println(b, len(b)) // [10 20 30]

	//Partial initialization
	d := [5]int{1: 100, 3: 200} // index:value
	fmt.Println(d)              // [0 100 0 200 0]

	// Accessing Elements
	arr1 := [3]string{"Go", "is", "fun"}

	fmt.Println(arr1[0]) // Go
	arr1[2] = "awesome"
	fmt.Println(arr1) // [Go is awesome]

	//Iterating Arrays
	//-Using for loop
	for i := 0; i < len(arr1); i++ {
		fmt.Printf("%s\n", arr1[i])
	}

	//Using range
	for idx, val := range arr1 {
		fmt.Printf("Index: %d, Value: %s\n", idx, val)
	}

	

	original := [3]int{1, 2, 3}
	copied := original
	copied[0] = 100
	fmt.Println("original array:", original) // [1 2 3]
	fmt.Println("copied array:", copied)     // [100 2 3]


	// _ is the blank identifier
	// It can be used to ignore values you don't need.
	// Commonly used in multiple assignments and loops.
	first, _ := someFunction()
	fmt.Println(first)
	// fmt.Println(second)

	notused := 122
	_ = notused


	// comparing arrays
	array1:= [3]int{1, 2, 3}
	array2:= [3]int{1, 2, 3}
	fmt.Println("comapre arrays",array1==array2) // true

//    Multidimensional Arrays

	var matrix [2][3]int
	matrix[0][1] = 5
	fmt.Printf("Matrix %v\n", matrix)

	grid := [2][2]int{{1, 2}, {3, 4}}

	fmt.Println(grid) // [[1 2] [3 4]]
}

func someFunction() (int, int) {
	return 99, 2
}
