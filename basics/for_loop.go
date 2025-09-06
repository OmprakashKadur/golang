package main

import "fmt"

func main() {

	//Basic for loop
	for i := 0; i < 5; i++ {
		fmt.Println("Iteration:", i)
	}

	//new syntax
	for i := range 10 {
		i++
		fmt.Println("new mtd", i)
	}

	//While-style loop
	i := 0
	for i < 5 {
		fmt.Println("While-style Iteration:", i)
		i++
	}

	// Infinite loop
	for {
		fmt.Println("Infinite Loop")
		break
	}

	// Range loop (over collections)
	// Slice
	numbers := []int{10, 20, 30, 40, 50}
	for index, value := range numbers {

		fmt.Printf("Index: %d, Value: %d\n", index, value)
	}

	//Map
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	for k, v := range m {
		fmt.Printf("Key: %s, Value: %d\n", k, v)
	}

	// String (iterates over runes)
	s := "Go!"
	for i, r := range s {
		fmt.Printf("Index :%d,Rune: %c\n", i, r)
	}

	// 5. Control statements (break, continue, goto)
	// break → exit loop.
	// continue → skip current iteration.
	// goto → not common, but available.

	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // Skip even numbers
		}
		if i == 5 {
			break // Exit the loop when i is 5
		}
		fmt.Println("OddNumber", i)
	}

	rows := 5
	// Nested loops with labels
	for i := 1; i < rows; i++ {
		// inner nloop for spaces before stars
		for j := 1; j < rows-i; j++ {
			fmt.Println(" ")
		}

		//inner loop for stars
		for k := 1; k <= 2*i-1; k++ {
			fmt.Println("*")
		}
		fmt.Println() // New line after each row
	}

	//Nested loops with labels

Outer:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if i*j > 4 {
				break Outer
			}
			fmt.Println(i, j)
		}
	}
}
