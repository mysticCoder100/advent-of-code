package day03

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

type Point struct {
	row, col int
}

var list = make([]Point, 0)

func getData() (map[Point]struct{}, error) {

	reader := bufio.NewReader(os.Stdin)
	rowRecord := make(map[Point]struct{})

	row := 0
	column := -1

	for {
		column++
		item, err := reader.ReadByte()

		if err != nil {
			if errors.Is(err, io.EOF) {
				return rowRecord, nil
			}

			return nil, err
		}

		if item == '\n' {
			row++
			column = -1
		}

		if item != '#' {
			continue
		}

		point := Point{row, column}
		list = append(list, point)
		rowRecord[point] = struct{}{}
	}
}

func ReadTree() {
	lookUp, err := getData()

	if err != nil {
		fmt.Println(err)
		return
	}
	sum := 0
	for i, point := range list {
		for j := i + 1; j < len(list); j++ {
			oppositePoint := list[j]
			// if oppositePoint.row != point.row {
			// 	continue
			// }

			dr := oppositePoint.row - point.row
			dc := oppositePoint.col - point.col

			cr := dc + oppositePoint.row
			cc := oppositePoint.col - dr

			d2r := dc + point.row
			d2c := point.col - dr

			cPoint := Point{cr, cc}
			dPoint := Point{d2r, d2c}

			_, cExists := lookUp[cPoint]
			_, dExists := lookUp[dPoint]

			if cExists && dExists {
				sum++
			}
		}
	}

	fmt.Println(sum / 2)
}
