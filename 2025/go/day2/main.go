package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const DIVISOR = 11

// The input is just a single line separated by commas
func parser(data []byte, atEOF bool) (int, []byte, error) {
	for j := range data {
		if data[j] == ',' || data[j] == '\n' {
			return j + 1, data[:j], nil
		}
	}
	return 0, nil, errors.New("EOF")

}

func isInvalidPartOne(n, cycle int) bool {
	str := strconv.Itoa(n)
	length := len(str)
	if length%cycle != 0 {
		return false
	}
	for left := 0; left < cycle; left++ {
		right := left + cycle
		for right < length {
			if str[left] != str[right] {
				return false
			}
			right += cycle
		}
	}
	return true
}

func isInvalidPartTwo(n int) bool {
	str := strconv.Itoa(n)
	length := len(str)
	for cycle := 1; cycle <= length/2; cycle++ {
		if isInvalidPartOne(n, cycle) {
			return true
		}
	}
	return false
}

func getInvalidIDs(low, high int) (int, int) {
	invalidIDs, count := 0, 0
	for ; low <= high; low++ {
		if isInvalidPartTwo(low) {
			invalidIDs += low
			count++
		}
	}
	return count, invalidIDs
}

func main() {
	file, err := os.Open("./input.dat")
	if err != nil {
		fmt.Println("Error opening file")
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(parser)
	invalidIDS := 0
	for scanner.Scan() {
		idRangeStr := scanner.Text()
		idRange := strings.Split(idRangeStr, "-")
		low, _ := strconv.Atoi(idRange[0])
		high, _ := strconv.Atoi(idRange[1])
		_, sum := getInvalidIDs(low, high)
		invalidIDS += sum
	}
	fmt.Println("Solution 1: ", invalidIDS)
}
