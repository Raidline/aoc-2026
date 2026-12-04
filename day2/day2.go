package day2

import (
	"fmt"
)

var waypoints = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func ExA(lines []string) (int, error) {

	currPos := 0
	sum := 0
	for _, l := range lines {
		for _, r := range l {
			waypointIdx := findIdx(r)

			if waypointIdx == -1 {
				return -1, fmt.Errorf("cannot find the rune %c, in the waypoints", r)
			}

			var jump int
			if waypointIdx > currPos {
				jump = waypointIdx - currPos
			} else if waypointIdx == currPos {
				jump = len(waypoints)
			} else {
				jump = len(waypoints) - (currPos - waypointIdx)
			}
			currPos = waypointIdx

			sum = sum + jump
		}
	}

	return sum, nil
}

func ExB(lines []string) (int, error) {
	line := lines[0]

	n := 0
	minIdx := -1
	for _, c := range line {
		idx := findIdx(c)
		if idx == -1 {
			return -1, fmt.Errorf("cannot find the rune %c, in the waypoints", c)
		}

		n++
		if idx != 0 && (minIdx == -1 || idx < minIdx) {
			minIdx = idx
		}
	}

	if n == 0 {
		return 0, nil
	}

	if minIdx == -1 {
		return len(waypoints) * n, nil
	}

	return len(waypoints)*(n-1) + minIdx, nil
}

func calcDist(curr, next int) int {
	if next > curr {
		return next - curr
	} else if curr == next {
		return len(waypoints)
	}

	return len(waypoints) - (curr - next)
}

func findIdx(r rune) int {

	for i, ch := range waypoints {
		if ch == r {
			return i
		}
	}

	return -1
}
