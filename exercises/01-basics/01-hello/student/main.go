package main

import "fmt"

func main() {
	// Task 1: Print your first message
	// TODO: Print "Hello, World!" to the console
	fmt.Println("Hello, World!")

	// Task 2: Create a personalized greeting
	// TODO: Call the greet function with different names
	greet("x")
	greet("y")
	greet("Z")

	// Task 3: Experiment with different print functions
	// TODO: Try different ways to print text
	val := 2025
	fmt.Printf("This is a number: %d\n", val)
	fmt.Printf("This is a type: %T\n", val)
	fmt.Printf("This is as string: %s\n", val)
	fmt.Printf("This is as float: %f\n", val)
	fmt.Printf("This is as boolean: %t\n", val)
	fmt.Printf("This is as hex: %x\n", val)
	fmt.Printf("This is as octal: %o\n", val)
	fmt.Printf("This is as binary: %b\n", val)
	fmt.Printf("This is as unicode: %c\n", val)

	// Task 4: Format your output
	// TODO: Create variables and format them nicely
	name := "Marek"
	age := 30
	balance := 21.370000003

	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Age: %d\n", age)
	fmt.Printf("Balance: %.2f\n", balance)

	// Task 5: Be creative!
	// TODO: Build something interesting with what you've learned
}

func greet(name string) {
	// TODO: Print a greeting with the given name
	fmt.Printf("Hello --> %s\n\n", name)
}
