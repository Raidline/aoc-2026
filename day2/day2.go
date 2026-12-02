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
			fmt.Printf("%c : ", r)
			waypointIdx := findIdx(r)
			fmt.Printf("the index for the rune is : [%d], and current : [%d]\n", waypointIdx, currPos)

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
			fmt.Printf("jump : [%d], sum : [%d] \n", jump, sum)
		}
	}

	return sum, nil
}

func findIdx(r rune) int {

	for i, ch := range waypoints {
		if ch == r {
			return i
		}
	}

	return -1
}
