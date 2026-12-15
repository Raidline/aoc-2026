package day8

import (
	"strconv"
	"strings"
)

func ExA(lines []string) (string, error) {
	// first line is the seed : Seed : abcde
	// second line is the password start position : 60 => Password Start: 60
	// third line is the password length : 8 => Password Len : 8

	// we start with the seed, and you need to extend the seed to copy the window of chars
	// but you need to reverse it

	// so if we have abcde as the seed
	// next iterations will be : [a]bcde(a) -> a[bc]dea(cb)
	// when the pass is long enough (which should equal or bigger than startPos + len)
	// get the pass from the starting char and the len => return that

	seed := strings.TrimSpace(strings.Split(lines[0], ":")[1])
	posStart, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[1], ":")[1]))
	passLen, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[2], ":")[1]))

	buf := make([]byte, 0, posStart+passLen+len(seed))
	buf = append(buf, seed...)

	startPoint, window := 0, 1
	for len(buf) < posStart+passLen {
		for i := startPoint + window - 1; i >= startPoint; i-- {
			buf = append(buf, buf[i])
		}
		startPoint++
		window++
	}

	return string(buf[posStart-1 : posStart+passLen-1]), nil
}

func ExB(lines []string) (string, error) {
	seed := strings.TrimSpace(strings.Split(lines[0], ":")[1])
	posStart, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[1], ":")[1]))
	convertedLen, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[2], ":")[1]))

	passStart := posStart + 100000000000000

	buf := make([]byte, 0, convertedLen)

	for i := passStart - 1; i < passStart-1+convertedLen; i++ {
		buf = append(buf, resolveSeedIndex(seed, i))
	}

	return string(buf), nil
}

func windowStart(seedLen, window int) int {
	return seedLen + (window * (window - 1) / 2)
}

func resolveSeedIndex(seed string, wantedIndex int) byte {
	seedLen := len(seed)

	for wantedIndex >= seedLen {

		lo, hi := 1, 1

		for windowStart(seedLen, hi) <= wantedIndex { // advance until the starting of a window goes over wantedIndex
			hi *= 2
		}

		for lo < hi-1 {
			mid := (lo + hi) / 2
			if windowStart(seedLen, mid) <= wantedIndex {
				lo = mid
			} else {
				hi = mid
			}
		}

		w := lo
		offset := wantedIndex - windowStart(seedLen, w)

		wantedIndex = 2*(w-1) - offset // remember! we reverse the string, so the index X is really the inverted which is 2W -1 (- offset) because windows copies from [w-1, 2w -2)
	}

	return seed[wantedIndex]
}
