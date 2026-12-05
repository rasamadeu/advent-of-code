package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

const PART1 = 2
const PART2 = 12

func getVoltage(bank string, digits int) int {
	current := []byte(bank[:digits])
	for i := digits; i < len(bank); i++ {
		for j := range digits - 1 {
			if current[j] < current[j+1] {
				current[j] = current[j+1]
				current[j+1] = '0'
			}
		}
		if bank[i] < current[digits-1] {
			continue
		}
		current[digits-1] = bank[i]
	}
	voltage, err := strconv.Atoi(string(current))
	if err != nil {
		log.Fatal("Could not convert []byte to int")
	}
	return voltage
}

func main() {
	file, err := os.Open("./input.dat")
	if err != nil {
		fmt.Println("Error opening file")
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	voltage := 0
	for scanner.Scan() {
		bank := scanner.Text()
		voltage += getVoltage(bank, PART2)
	}
	fmt.Println("Voltage: ", voltage)
}
