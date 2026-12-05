package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("./input.dat")
	if err != nil {
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	fresh, available := getDB(scanner)
	count := 0
	for i := range available {
		if fresh.Contains(available[i]) {
			count++
		}
	}
	fmt.Println("Solution Part 1: ", count)
	fmt.Println("Solution Part 2: ", fresh.Count())

}
