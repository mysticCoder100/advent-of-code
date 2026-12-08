package day01

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
)

var numberIds []int

func readData() error {
	file, err := os.Open("2026/day01/data.txt")

	if err != nil {
		return errors.New(fmt.Sprintf("Unable to open file: %s\n", err))
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		number, err := strconv.Atoi(line)

		if err != nil {
			return err
		}

		numberIds = append(numberIds, number)
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

func Gift() {
	err := readData()

	if err != nil {
		panic(err)
	}

	frequencyLookUp := make(map[int]int)
	topThree := make([][2]int, 3)

	for _, v := range numberIds {
		frequencyLookUp[v]++
	}

	for id, count := range frequencyLookUp {
		for i := 0; i < len(topThree); i++ {
			if topThree[i][1] == 0 || count < topThree[i][1] {
				for j := len(topThree) - 1; j > i; j-- {
					topThree[j] = topThree[j-1]
				}
				topThree[i] = [2]int{id, count}
				break
			}
		}
	}

	mul := 1
	for _, v := range topThree {
		mul *= v[0]
	}

	fmt.Println(mul)
}
