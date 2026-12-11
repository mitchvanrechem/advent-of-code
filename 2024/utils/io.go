package utils

import (
	"bufio"
	"fmt"
	"os"
)

func ReadInput(filePath string) *bufio.Scanner {
	f, err := os.Open(filePath)
	if err != nil {
		panic(fmt.Errorf("could not open file: %v", err))
	}

	s := bufio.NewScanner(f)
	s.Split(bufio.ScanLines)

	return s
}
