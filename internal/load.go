package internal

import (
	"bufio"
	"os"
)

const inputFolder = "input"

func LoadFromFile(file string) []string {

	filePt, err := os.Open(inputFolder + "/" + file)

	if err != nil {
		panic(err)
	}

	defer func() {
		if err := filePt.Close(); err != nil {
			panic(err)
		}
	}()

	var result []string

	s := bufio.NewScanner(filePt)

	for s.Scan() {
		t := s.Text()

		if len(t) != 0 {
			result = append(result, t)
		}
	}

	if err := s.Err(); err != nil {
		panic(err)
	}

	return result
}
