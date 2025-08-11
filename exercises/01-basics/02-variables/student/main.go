package main

import "fmt"

func main() {
	task1()
	task2()
	task3()
	task4()
	task5()
	task6()
}

func task1() {
	fmt.Println("=== Task 1: Variable Declaration ===")
	// TODO: Declare variables using different methods

	var name string = "John"
	year := 2025

	var (
		x = 10
		y = 20
	)

	var i, j int = 1, 2

	fmt.Printf(
		" Name: %s\n Year: %d\n X: %d\n Y: %d\n I: %d\n J: %d\n\n",
		name, year, x, y, i, j,
	)
}

func task2() {
	fmt.Println("\n=== Task 2: Different Data Types ===")
	// TODO: Create variables of different types

	i := 10
	f := 21.37
	s := "Hello"
	bo := true
	var by byte = 33
	var r rune = 128584

	fmt.Printf("Integer: %d\n", i)
	fmt.Printf("Float: %.1f\n", f)
	fmt.Printf("String: %s\n", s)
	fmt.Printf("Boolean: %t\n", bo)
	fmt.Printf("Byte: %d (ASCII: %c)\n", by, by)
	fmt.Printf("Rune: %d (Unicode: %c)\n", r, r)
	fmt.Println()
}

func task3() {
	fmt.Println("\n=== Task 3: Type Conversion ===")
	// TODO: Practice type conversions

	var i int = 10
	var f float64 = 21.37

	fmt.Printf("Integer: %d\n", i)
	fmt.Printf("Integer to float: %f\n", float64(i))

	fmt.Printf("Float: %f\n", f)
	fmt.Printf("Float to integer: %d\n", int(f))

	fmt.Println()
}

func task4() {
	fmt.Println("\n=== Task 4: Constants ===")
	// TODO: Work with constants

	const pi, epsilon float64 = 3.14, 1e-6

	fmt.Printf("Pi: %f\n", pi)
	fmt.Printf("Epsilon: %f\n", epsilon)

	fmt.Printf("Area of circle: %f\n", pi*21.37*21.37)

	fmt.Println()
}

var x int = 10

func task5() {
	fmt.Println("\n=== Task 5: Variable Scope ===")

	// TODO: Demonstrate variable scope

	fmt.Printf("X global: %d\n", x)

	var x int = 20
	fmt.Printf("X local: %d\n", x)

	{
		var x int = 30
		fmt.Printf("X block: %d\n", x)
	}

	fmt.Printf("X after block: %d\n", x)
	fmt.Println()
}

func task6() {
	fmt.Println("\n=== Task 6: Practical Application ===")
	// TODO: Create a simple calculator

	fmt.Println("Enter a number: ")
	var num1 int
	fmt.Scanln(&num1)

	fmt.Println("Enter another number: ")
	var num2 int
	fmt.Scanln(&num2)

	operator := ""
	fmt.Println("Enter an operator: ")
	fmt.Scanln(&operator)

	var result int

	switch operator {
	case "+":
		result = num1 + num2
	case "-":
		result = num1 - num2
	case "*":
		result = num1 * num2
	case "/":
		result = num1 / num2
	default:
		fmt.Println("Invalid operator")
	}

	fmt.Printf("Result: %d\n", result)
	fmt.Println()
}
