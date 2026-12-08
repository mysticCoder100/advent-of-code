package day02

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

var positions = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var colours = []byte{
	'r', 'o', 'y', 'g', 'b', 'v',
}

var movementSteps = map[byte]int{
	'r': 6,
	'v': 5,
	'b': 4,
	'g': 3,
	'y': 2,
	'o': 1,
}

func Movment() error {
	file, err := os.Open("2026/day02/data.txt")

	if err != nil {
		return errors.New(fmt.Sprintf("Unable to open file: %s\n", err))
	}

	defer file.Close()

	current := byte('r')

	reader := bufio.NewReader(file)
	sum := 0

	for {
		next, err := reader.ReadByte()

		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println(sum)
				return nil
			}
			return err
		}

		steps := (positions[next] - positions[current] + 6) % 6
		if steps == 0 {
			steps = 6
		}

		current = next
		sum += steps
	}
}
