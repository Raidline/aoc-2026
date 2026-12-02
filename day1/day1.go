package day1

import (
	"raidline/aoc2026/utils"
	"strconv"
)

func ExA(lines []string) (int, error) {
	topK := utils.NewTopKHeap(3)
	for _, l := range lines {
		n, err := strconv.Atoi(l)

		if err != nil {
			return -1, err
		}
		topK.Insert(n)
	}

	remaining := topK.TopK()

	result := 1

	for _, v := range remaining {
		result = result * v
	}

	return result, nil
}

func ExA2(lines []string) (int, error) {
	topK := utils.NewTopKHeap(3)
	for _, l := range lines {
		n, err := strconv.Atoi(l)

		if err != nil {
			return -1, err
		}
		topK.Insert(n)
	}

	remaining := topK.BottomK()

	result := 1

	for _, v := range remaining {
		result = result * v
	}

	return result, nil
}
