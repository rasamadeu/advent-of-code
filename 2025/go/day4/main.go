package main

import (
	"bufio"
	"fmt"
	"os"
)

const SIZE = 136
const filled = '@'
const empty = '.'

type rollMap [SIZE][SIZE]byte

func removeRolls(rolls *rollMap) int {
	count := 0
	for y := range SIZE {
		for x := range SIZE {
			if rolls[y][x] != filled {
				continue
			}
			if accessibleRoll(rolls, y, x) {
				count++
				rolls[y][x] = empty
			}
		}
	}
	return count
}

func accessibleRoll(rolls *rollMap, y, x int) bool {
	neighbors := 0
	for i := -1; i <= 1; i++ {
		posY := y + i
		if posY < 0 || posY >= SIZE {
			continue
		}
		for j := -1; j <= 1; j++ {
			posX := x + j
			if i == 0 && j == 0 || posX < 0 || posX >= SIZE {
				continue
			}
			if rolls[posY][posX] == filled {
				neighbors++
			}
			if neighbors == 4 {
				return false
			}
		}
	}
	return true
}

func main() {
	file, err := os.Open("./input.dat")
	if err != nil {
		fmt.Println("Error opening file")
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	rolls := rollMap{}
	// Build rolls
	i := 0
	for scanner.Scan() {
		rolls[i] = [SIZE]byte(scanner.Bytes())
		i++
	}
	count := 0
	for {
		removed := removeRolls(&rolls)
		if removed == 0 {
			break
		}
		count += removed
	}
	fmt.Println("Solution: ", count)
}
