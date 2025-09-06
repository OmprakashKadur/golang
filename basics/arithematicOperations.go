package basics

import "fmt"
import "math"

func main() {
	var a, b int = 10, 3
	var result int

	result = a + b
	fmt.Println("Addition:", result)

	result = a - b
	fmt.Println("Subtraction:", result)

	result = a * b
	fmt.Println("Multiplication:", result)

	result = a / b
	fmt.Println("Division:", result)

	result = a % b
	fmt.Println("Modulus:", result)
	a++
	fmt.Println("Increment:", a)
	a--
	fmt.Println("Decrement:", a)
	a += 5
	fmt.Println("a += 5 :", a)
	a -= 2
	fmt.Println("a -= 2 :", a)
	a *= 2
	fmt.Println("a *= 2 :", a)
	a /= 3
	fmt.Println("a /= 3 :", a)
	a %= 2
	fmt.Println("a %= 2 :", a)

	const p float64 = 22 / 7.0
	fmt.Println("Constant p:", p)

	// Complex Numbers
	//c1 := complex(2, 3) // 2 + 3i
	//c2 := complex(1, 4)
	//
	//fmt.Println(c1 + c2) // (3+7i)
	//fmt.Println(c1 * c2) // (-10+11i)

	var maxInt int64 = 7892354458795437834

	maxInt = maxInt + 1
	fmt.Println("Max Int64:", maxInt)

	big := math.MaxFloat64
	fmt.Println("Max float64:", big)
	fmt.Println("Overflow:", big*2) // +Inf

	small := 1e-320
	fmt.Println("Underflow:", small/1e100) // 0

	nan := math.Sqrt(-1)
	fmt.Println("NaN example:", nan)

	var u uint8 = 0
	u--
	fmt.Println("underflow wrap", u) // 255 (underflow wrap)
}
