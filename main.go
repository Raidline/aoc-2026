package main

import (
	"fmt"
	"raidline/aoc2026/day9"
	"raidline/aoc2026/internal"
)

func main() {

	fmt.Println("Running exercise 9A")

	lines := internal.LoadFromFile("day9.txt")

	n, err := day9.ExA(lines)

	if err != nil {
		fmt.Printf("there as been an error while running the exercise : [%s]", err.Error())
		return
	}

	fmt.Printf("The result for the exercise is : [%d]", n)
}
