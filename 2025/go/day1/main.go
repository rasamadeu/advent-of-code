package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func getMove(str string) (move int) {
	num, err := strconv.Atoi(str[1:])
	if err != nil {
		fmt.Printf("Error converting %s to int\n", str[1:])
	}
	switch str[0] {
	case 'L':
		return -num
	case 'R':
		return num
	}
	return 0
}

func getClicks(previous, move int) int {
	next := (previous + move)
	clicks := next / 100
	// We crossed 0 at least once (<) or we arrive at exactly 0 (==)
	if next <= 0 {
		clicks = -clicks + 1
		//except if we started at 0
		if previous == 0 {
			return clicks - 1
		}
	}
	return clicks
}

func main() {

	file, err := os.Open("./input.dat")
	if err != nil {
		fmt.Println("Error opening ./input.dat: ", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	pos := 50
	solution1, solution2 := 0, 0
	for scanner.Scan() {
		move := getMove(scanner.Text())
		next := (pos + move) % 100
		if next < 0 {
			next += 100
		}
		if next == 0 {
			solution1++
		}
		clicks := getClicks(pos, move)
		solution2 += clicks
		pos = next
	}
	fmt.Printf("Solution 1: %d\n", solution1)
	fmt.Printf("Solution 2: %d\n", solution2)
}
