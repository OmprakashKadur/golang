package main

import "fmt"
import "math/rand"
import "time"

func main() {

	source := rand.NewSource(time.Now().UnixNano())
	random := rand.New(source)
	// fmt.Println("source", source)
	// fmt.Println("random", random)
	target := random.Intn(100) + 1
	fmt.Println("target", target)

	fmt.Println("Welcome to the Guessing Game!")
	fmt.Println("I am thinking of a number between 1 and 100.")
	fmt.Println("Can you guess what it is?	")

	var guess int

	for {
		fmt.Println("Enter your guess: ")
		fmt.Scanln(&guess) // & memory address of guess variable this scan will update the guess variable

		if guess == target {
			fmt.Print("Congratulations! You guessed the correct number:", target)
			break
		}
		if guess < target {
			fmt.Println("Too low! Try again.")
		} else {
			fmt.Println("Too high! Try again.")
		}

	}

}
