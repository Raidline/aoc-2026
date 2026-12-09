package main

import (
	"fmt"
	"raidline/aoc2026/day5"
	"raidline/aoc2026/internal"
)

func main() {

	fmt.Println("Running exercise 5B")

	lines := internal.LoadFromFile("day5.txt")

	n, err := day5.ExB(lines)

	if err != nil {
		fmt.Printf("there as been an error while running the exercise : [%s]", err.Error())
		return
	}

	fmt.Printf("The result for the exercise is : [%d]", n)
}
