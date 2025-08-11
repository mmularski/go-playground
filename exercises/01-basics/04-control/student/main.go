package main

import "fmt"

func main() {
	// Task 1: If Statements
	// TODO: Work with if statements and conditions
	number := 1764

	if number%2 == 0 {
		fmt.Println("The number is even")

		if number < 10000 && number > 1000 {
			fmt.Println("The number is between 1000 and 10000")
		} else if number < 1000 {
			fmt.Println("The number is less than 1000")
		} else {
			fmt.Println("The number is greater than 10000")
		}
	} else {
		fmt.Println("The number is odd")
	}

	// Task 2: Switch Statements
	// TODO: Use switch statements
	day := "Monday"
	switch day {
	case "Monday":
		fmt.Println("Today is Monday")
	}

	switch {
	case day == "Monday":
		fmt.Println("Today is Monday")
	case day == "Tuesday":
		fmt.Println("Today is Tuesday")
	case day == "Wednesday":
		fmt.Println("Today is Wednesday")
	}

	switch number := 10; {
	case number > 0:
		fmt.Println("The number is positive")
		fallthrough
	case number%2 == 0:
		fmt.Println("The number is even")
		fallthrough
	default:
		fmt.Println("Default case")
	}

	// Task 3: For Loops
	// TODO: Create different types of for loops

	for i := 0; i < 10; i++ {
		if i == 5 {
			fmt.Printf("\n Skipping 5... \n")
			continue
		}

		fmt.Printf("%d ", i)
	}

	fmt.Println()

	j := 20
	for j >= 10 {
		fmt.Printf("%d ", j)
		j--
	}

	fmt.Println()

	k := 20
	for {
		fmt.Printf("%d ", k)

		k++

		if k > 30 {
			break
		}
	}

	// Task 4: Range Loops
	// TODO: Use range with different data types
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	mapNumbers := map[int]int{1: 1, 2: 2, 3: 3, 4: 4, 5: 5, 6: 6, 7: 7, 8: 8, 9: 9, 10: 10}
	stringNumbers := "12345678910"

	fmt.Println("numbers")
	for index, number := range numbers {
		fmt.Printf("Index: %d, Number: %d\n", index, number)
	}

	fmt.Println("mapNumbers")
	for key, number := range mapNumbers {
		fmt.Printf("Key: %d, Number: %d\n", key, number)
	}

	fmt.Println("stringNumbers")
	for _, number := range stringNumbers {
		fmt.Printf("Number: %c\n", number)
	}

	// Task 5: Break and Continue
	// TODO: Use break and continue in loops

Loop:
	for {
		for i := 0; ; i++ {
			fmt.Printf("%d, ", i)

			if i%100 == 0 {
				fmt.Println("Skipping modulo 100...")
				continue
			}

			if i == 201 {
				fmt.Println("Breaking at 201")
				break Loop
			}
		}
	}

	// Task 6: Nested Loops
	// TODO: Create nested loop structures

	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			fmt.Printf("[%d, %d], ", i, j)

			if j == 9 {
				fmt.Println()
			}
		}
	}
}
