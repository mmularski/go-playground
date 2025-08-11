package main

import (
	"fmt"
	"slices"
	"sort"
)

func main() {
	// Task 1: Arrays
	// TODO: Work with fixed-size arrays

	numbers := [3]int{1, 2, 3}
	strings := [3]string{"a", "b", "c"}
	//bools := [...]bool{true, false, true}

	for _, number := range numbers {
		fmt.Println(number)
	}

	strings[2] = "d"
	fmt.Println(strings[2])
	// fmt.Println(strings[5])

	// Task 2: Slices
	// TODO: Work with dynamic slices

	sliceInts := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println(sliceInts)

	sliceStrings := make([]string, 3)
	sliceStrings[0] = "a"
	sliceStrings[1] = "b"
	sliceStrings[2] = "c"

	//sliceBools := make([]bool, 3)

	sliceIntss := sliceInts[5:]
	fmt.Println(sliceIntss)

	fmt.Println(sliceInts)
	fmt.Println(len(sliceInts))
	fmt.Println(cap(sliceInts))

	sliceInts = append(sliceInts, 16, 17, 18, 19, 20)
	fmt.Println(sliceInts)
	fmt.Println(len(sliceInts))
	fmt.Println(cap(sliceInts))

	// Task 3: Maps
	// TODO: Work with key-value pairs

	mapInts := map[string]int{
		"a": 1,
		"b": 2,
		"c": 3,
	}
	fmt.Println(mapInts)

	var mapNil map[string]int
	fmt.Println(mapNil)

	value, exists := mapInts["b"]
	fmt.Println(value, exists)
	value2, exists2 := mapInts["d"]
	fmt.Println(value2, exists2)

	mapInts["d"] = 4
	fmt.Println(mapInts)

	delete(mapInts, "d")
	fmt.Println(mapInts)

	for key, value := range mapInts {
		fmt.Println(key, value)
	}

	// Task 4: Collection Operations
	// TODO: Perform common operations on collections

	sliceFour := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, -40, 15, 16, 17, 18, 19, 20}
	max := sliceFour[0]
	min := sliceFour[0]

	for _, value := range sliceFour {
		if value > max {
			max = value
		}
		if value < min {
			min = value
		}
	}

	fmt.Printf("min: %d, max: %d\n", min, max)

	// sort
	fmt.Println("sliceFour: ", sliceFour)
	sort.Ints(sliceFour)

	fmt.Println("sliceFour: ", sliceFour)
	slices.SortFunc(sliceFour, func(a, b int) int {
		return b - a
	})
	fmt.Println("sliceFour: ", sliceFour)

	//duplicates
	inputInts := []int{1, 2, 2, 3, 4, 4, 5, 5, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 20, 10, 15, 12, 11, 11}
	seen := make(map[int]bool)
	uniques := []int{}

	for _, value := range inputInts {
		if !seen[value] {
			uniques = append(uniques, value)
			seen[value] = true
		}
	}

	fmt.Printf("inputInts: %v\n", inputInts)
	fmt.Printf("uniques: %v\n", uniques)

	// Task 5: Nested Collections
	// TODO: Work with nested structures

	sliceMatrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
		{10, 11, 12, 13},
	}
	fmt.Println(sliceMatrix)

	for _, row := range sliceMatrix {
		for _, value := range row {
			fmt.Printf("%d ", value)
		}
		fmt.Println()
	}

	mapMatrix := map[string]map[string]int{
		"a": {
			"b": 1,
			"c": 2,
		},
	}
	fmt.Println(mapMatrix)

	sliceMap := []map[string]int{
		{
			"a": 1,
			"b": 2,
		},
		{
			"d": 4,
		},
	}
	fmt.Println(sliceMap)

	sliceMap[1]["c"] = 3
	fmt.Println(sliceMap)

	// Task 6: Practical Application
	// TODO: Create an inventory management system
}
