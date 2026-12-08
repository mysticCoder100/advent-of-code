package day02

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

var current byte = 'r'

func MovmentTwo() error {

	reader := bufio.NewReader(os.Stdin)
	sum := 0
	countLookUp := make(map[byte]int)
	count := 0

	for {
		next, err := reader.ReadByte()

		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}

		if next == '\n' || next == ' ' || next == '\t' {
			continue
		}

		if _, ok := countLookUp[next]; !ok {
			count++
		}

		countLookUp[next]++
	}

	for count > 0 {
		var next byte

		for i := 6; i > 0; i-- {
			position := positions[current]
			nextLargestIndex := (position + i) % 6

			color := colours[nextLargestIndex]
			t, ok := countLookUp[color]

			if ok {
				if t <= 0 {
					continue
				}
				next = color
				break
			}

		}

		steps := (positions[next] - positions[current] + 6) % 6
		if steps == 0 {
			steps = 6
		}
		sum += steps + 6*(countLookUp[next]-1)
		countLookUp[next] = 0
		current = next
		count--
	}

	fmt.Println(sum)

	return nil
}
