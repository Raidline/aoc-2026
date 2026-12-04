package main

import (
	"fmt"
	"raidline/aoc2026/day4"
	"raidline/aoc2026/internal"
)

func main() {

	fmt.Println("Running exercise 4A")

	lines := internal.LoadFromFile("day4b.txt")

	n, err := day4.ExA(lines)

	if err != nil {
		fmt.Printf("there as been an error while running the exercise : [%s]", err.Error())
		return
	}

	fmt.Printf("The result for the exercise is : [%d]", n)
}
