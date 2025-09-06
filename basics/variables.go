package basics

import "fmt"

var globalVar = "I am global"
func main() {
	// var age int              // Without initialization
	// var name string = "John" // With initialization
	// var name1 = "omee"

//Short Variable Declaration (:=)  - only inside functions
	// count := 10
	// lastName := "Smith"

//  Multiple Variables
    //   var a, b, c int = 1, 2, 3
    //   x, y := 10, "hello"

// Constants (const)
     //const PI = 3.14159
     //const Greeting string = "Hello"

	// Default Values
	  // Numeric Types : 0
	  // String Type : ""
	  // Boolean Type : false
      // Pointers, slices, maps,functions, and structs : nil

	// Scope of Variables
       // Package level (outside functions).
       // Function level (inside functions).
       // Block level (inside {}).
	   fmt.Println("Global:", globalVar)

printname()
}

func printname(){
	firstname :="omeee"
	fmt.Println("First Name:", firstname)
}