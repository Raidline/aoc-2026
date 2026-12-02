package main

import (
	"fmt"
	"raidline/aoc2026/day1"
	"raidline/aoc2026/internal"
)

func main() {
	lines := internal.LoadFromFile("da1.txt")

	n, err := day1.ExA(lines)

	if err != nil {
		fmt.Printf("there as been an error while running the exercise : [%s]", err.Error())
		return
	}

	fmt.Printf("The result for the exercise is : [%d]", n)
}
