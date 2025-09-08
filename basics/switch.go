package main

import "fmt"

func main() {
	day := 5

	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
		fallthrough
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6, 7:
		fmt.Println("Weekend")

	default:
		fmt.Println("No day")
	}

	//If you want execution to continue to the next case, use fallthrough.

	//Type Switch

	var i interface{} = true

	switch v := i.(type) {
	case int:
		fmt.Println("Integer:", v)
	case string:
		fmt.Println("String:", v)
	default:
		fmt.Println("Unknown type")
	}

	//6. Nested Switch

	num :=-10
	switch{
	case num>0:
		switch {
		case num<5:
			fmt.Println("Positive and less than 5")
		case num<10:
			fmt.Println("Positive and less than 10")
		default:
			fmt.Println("Positive and 10 or more")
		}
	case num<0:
		fmt.Println("Negative number")
	}

	  // Switch without expression
	   numb :=2
	   switch {
	   case numb%3 ==0 && numb%5==0:
		   fmt.Println("FizzBuzz")
	   case numb%3 ==0:
		   fmt.Println("Fizz")
	   case numb%5 ==0:
		   fmt.Println("Buzz")
	   default:
		   fmt.Println(numb)
	   }
}
