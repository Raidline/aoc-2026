package internal

import (
	"bufio"
	"io"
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

	r := bufio.NewReader(filePt)

	var result []string
	for {
		b, err := r.ReadBytes('\n')

		if err != nil && err != io.EOF {
			panic(err)
		}

		if b == nil {
			break
		}

		result = append(result, string(b))
	}

	return result
}
