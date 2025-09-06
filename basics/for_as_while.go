package main

import "fmt"

func main() {

	//While-style loop
	i := 0
	for i < 5 {
		fmt.Println("While-style Iteration:", i)
		i++
	}

	// for as while with break

	sum := 0
	for {
		sum += 10
		fmt.Println("sum:", sum)
		if sum >= 50 {
			break
		}
	}
	num := 1

	for num <= 10 {
		if num%2 == 0 {
			num++
			continue
		}
		fmt.Println("Odd Number:", num)
		num++
	}

	// Infinite loop
	for {
		fmt.Println("Infinite Loop")
		break
	}
}
