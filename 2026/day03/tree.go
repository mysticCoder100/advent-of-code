package day03

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

func readData() (map[int]map[int]byte, error) {

	reader := bufio.NewReader(os.Stdin)
	rowRecord := make(map[int]map[int]byte)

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

		if _, ok := rowRecord[row]; !ok {
			rowRecord[row] = make(map[int]byte)
		}

		rowRecord[row][column] = item
	}

}

func GetCount() {
	record, err := readData()

	if err != nil {
		panic(err)
	}

	sum := 0
	for row, rows := range record {

		for colNumber := range rows {
			for lookupId := range rows {
				if lookupId == colNumber || lookupId < colNumber {
					continue
				}

				dr := row - row
				dc := lookupId - colNumber

				_, heightOk := record[row+dc][lookupId+dr]
				_, widthOk := record[row+dc][colNumber+dr]

				if !heightOk || !widthOk {
					continue
				}

				sum++

			}

		}

	}

	fmt.Println(sum)
}
