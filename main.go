package main

import (
	"fmt"
	"raidline/aoc2026/day2"
	"raidline/aoc2026/internal"
)

func main() {

	fmt.Println("Running exercise 2A")

	lines := internal.LoadFromFile("day2.txt")

	n, err := day2.ExA(lines)

	if err != nil {
		fmt.Printf("there as been an error while running the exercise : [%s]", err.Error())
		return
	}

	fmt.Printf("The result for the exercise is : [%d]", n)
}
