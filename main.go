package main

import (
	"fmt"
	"pandas/pkg/series"
)

func main() {
	// Create a Series from integers
	intData := []int64{1, 2, 3, 4, 5}
	s1, err := series.NewSeries(intData, series.WithName("numbers"))
	if err != nil {
		panic(err)
	}

	fmt.Println("Integer Series:")
	fmt.Println(s1)
	fmt.Println()

	// Create a Series from strings
	stringData := []string{"apple", "banana", "cherry", "date"}
	s2, err := series.NewSeries(stringData, series.WithName("fruits"))
	if err != nil {
		panic(err)
	}

	fmt.Println("String Series:")
	fmt.Println(s2)
	fmt.Println()

	// Access elements
	fmt.Printf("First element of s1: %v\n", s1.Get(0))
	fmt.Printf("Element at index 2 of s2: %v\n", s2.Loc(2))
	fmt.Println()

	// Slice operations
	fmt.Println("First 3 elements of s1:")
	fmt.Println(s1.Head(3))
	fmt.Println()

	fmt.Println("Last 2 elements of s2:")
	fmt.Println(s2.Tail(2))
}
