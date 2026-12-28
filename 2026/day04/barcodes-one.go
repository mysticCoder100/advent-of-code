package day04

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func prepareData(part int) {
	// 	file, err := os.Open("2026/day04/sample-1.txt")
	//
	// 	if err != nil {
	// 		panic(err)
	// 	}

	scanner := bufio.NewScanner(os.Stdin)

	sum := 0
	var data strings.Builder
	for scanner.Scan() {
		if part != 2 {
			sum += processInput(scanner.Text())
		} else {
			data.WriteString(scanner.Text())
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading standard input:", err)
	}

	if part == 2 {
		sum = processInput(data.String())
	}

	fmt.Println(sum)
}

func processInput(line string) int {
	for k := 1; k <= len(line); k++ {
		if processSequence(line, k) {
			return k
		}
	}
	return len(line)
}

func processSequence(line string, sequenceLength int) bool {
	expected := make([]byte, sequenceLength) // 0 means unset
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '?' {
			continue
		}
		r := i % sequenceLength
		if expected[r] == 0 {
			expected[r] = c
		} else if expected[r] != c {
			return false
		}
	}
	return true
}

func Run(part int) {
	prepareData(part)
}
