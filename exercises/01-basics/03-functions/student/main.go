package main

import (
	"fmt"
	"math"
)

func main() {
	// Task 1: Basic Functions
	// TODO: Create and use basic functions
	basicFunc()
	fmt.Printf("The sum of 1 and 4 is %d\n", funcWithParameters(1, 4))
	fmt.Printf("The sum of 1,2,3,4,5,6,7,8,9,10 is %d\n", funcWithMultipleParams(1, 2, 3, 4, 5, 6, 7, 8, 9, 10))

	// Task 2: Multiple Return Values
	// TODO: Work with functions that return multiple values
	value, isEven := funcMultipleReturnValues(2)
	fmt.Printf("The value is %d and is even is %t\n", value, isEven)

	value, _, str := funcThreeReturnValues(3)
	fmt.Printf("The value is %d and the string is %s\n", value, str)

	// Task 3: Named Return Values
	// TODO: Use named return values
	first, second, third := funcNamedReturnValues()
	fmt.Printf("The first value is %d, the second value is %c and the third value is %f\n", first, second, third)

	// Task 4: Variadic Functions
	// TODO: Create and use variadic functions
	funcVariadicInt(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	funcVariadicString("Hello", "World", "Go", "is", "fun")

	maxPool := []int{-1, -19, 10, 45, 100, 9, 97, 4}
	max := findMax(maxPool...)
	fmt.Printf("The max value of the numbers %v is %d\n", maxPool, max)

	// Task 5: Function Types
	// TODO: Use functions as values
	type calculatorFunction func(a int, b int) (result float64)

	var calculatorSum calculatorFunction = func(a int, b int) float64 {
		return float64(a + b)
	}

	getCalculatorSumFunc := func() calculatorFunction {
		return calculatorSum
	}

	calculate := func(a int, b int, funcCall calculatorFunction) float64 {
		return funcCall(a, b)
	}

	sumResult := calculate(1, 2, getCalculatorSumFunc())
	fmt.Printf("The sum of 1 and 2 is %f\n", sumResult)

	// Task 6: Anonymous Functions and Closures
	// TODO: Create anonymous functions and closures

	oneSecondResult := func(a float64, b float64) float64 {
		return math.Abs(a / b)
	}(1.0, 2.0)
	fmt.Printf("The one second result is %f\n", oneSecondResult)

	substractResult := calculate(1, 2, func(a int, b int) float64 {
		return float64(a - b)
	})
	substractResultCasted := calculate(2, 1, calculatorFunction(func(a int, b int) float64 {
		return float64(a - b)
	}))

	fmt.Printf("The substract of 1 and 2 is %f\n", substractResult)
	fmt.Printf("The substract of 2 and 1 is %f\n", substractResultCasted)

	// Task 7: Recursion
	// TODO: Implement recursive functions
	fmt.Printf("The factorial of 10 is %d\n", factorial(10))
	fmt.Printf("The fibonacci of 11 is %d\n", fibonacci(11))
	fmt.Printf("The sum of the numbers 1,2,3,4,5,6,7,8,9,10 is %d\n", sumOfNumbers(1, 2, 3, 4, 5, 6, 7, 8, 9, 10))
}

func basicFunc() {
	fmt.Println("Hello, World!")
}

func funcWithParameters(a int, b int) int {
	return a + b
}

func funcWithMultipleParams(numbers ...int) (sum int) {
	for _, number := range numbers {
		sum += number
	}

	return
}

func funcMultipleReturnValues(value int) (int, bool) {
	return value, value%2 == 0
}

func funcThreeReturnValues(value int) (int, bool, string) {
	return value, value%2 == 0, "Three"
}

func funcNamedReturnValues() (first int, second rune, _ float64) {
	first = 1
	second = 15165
	third := 3.9371923791287398127398179

	return first, second, third
}

func funcVariadicInt(numbers ...int) {
	sum := 0

	for _, number := range numbers {
		sum += number
	}

	fmt.Printf("The sum of the numbers %v is %d\n", numbers, sum)
}

func funcVariadicString(strings ...string) {
	concatenated := ""

	for _, string := range strings {
		concatenated += string
	}

	fmt.Printf("The concatenated string is %s\n", concatenated)
}

func findMax(numbers ...int) (max int) {
	max = numbers[0]

	for _, number := range numbers {
		max = int(math.Max(float64(max), float64(number)))
	}

	return
}

func factorial(n int) int {
	if n == 0 {
		return 1
	}

	return n * factorial(n-1)
}

func fibonacci(n int) int {
	if n <= 1 {
		return n
	}

	return fibonacci(n-1) + fibonacci(n-2)
}

func sumOfNumbers(numbers ...int) int {
	if len(numbers) == 1 {
		return numbers[0]
	}

	return numbers[0] + sumOfNumbers(numbers[1:]...)
}
