package day4

import (
	"fmt"
	"raidline/aoc2026/utils"
)

const wildcard = '?'
const sentinel = '-'

// this code also works for 4B, because we just consider 1 string.. but the algo is the same
func ExA(lines []string) (int, error) {
	sum := 0

	for i := range len(lines) {
		line := lines[i]
		var windows []string

		for k := 0; k < len(line); k++ {
			str := line[:k+1]

			if len(windows) == 0 {
				windows = append(windows, str)
			} else {
				var kept []string
				for _, w := range windows {
					target := k % len(w)
					c := line[k]

					switch {
					case c == wildcard || w[target] == c:
					case w[target] == wildcard:
						w = replaceAt(w, target, c)
					default:
						continue
					}
					kept = append(kept, w)
				}

				windows = append(kept, str)
			}
		}

		m, _ := utils.NewMinHeap(windows).Peek()

		fmt.Println(m)
		sum = sum + len(m)
	}

	return sum, nil
}

func remove(slice []string, s int) []string {
	return append(slice[:s], slice[s+1:]...)
}

func replaceAt(s string, i int, c byte) string {
	b := []byte(s)
	b[i] = c
	return string(b)
}
