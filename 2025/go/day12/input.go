package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"strings"
)

func parseTree(fields []string) tree {
	size := strings.Split(fields[0][:len(fields[0])-1], "x")
	width, err := strconv.Atoi(size[0])
	if err != nil {
		log.Fatal(err)
	}
	height, err := strconv.Atoi(size[1])
	if err != nil {
		log.Fatal(err)
	}
	t := tree{
		width:        width,
		height:       height,
		area:         make([][]bool, height),
		presentCount: make(map[int]int),
	}
	for i := range t.area {
		t.area[i] = make([]bool, width)
	}
	for i := range fields[1:] {
		n, err := strconv.Atoi(fields[i+1])
		if err != nil {
			log.Fatal(err)
		}
		if n != 0 {
			t.presentCount[i] = n
		}
	}
	return t
}

func getInput(filepath string) (map[int]present, []tree) {
	presents := map[int]present{}
	trees := []tree{}
	file, err := os.Open(filepath)
	if err != nil {
		log.Fatal(err)
	}
	scanner := bufio.NewScanner(file)
	var presentIndex, y int
	for scanner.Scan() {
		line := scanner.Text()
		length := len(line)
		if length == 0 {
			continue
		}
		// If line ends with :, then we reach a new present
		// Reset y coordinate and assign new index to presentIndex
		if line[length-1] == ':' {
			presentIndex, err = strconv.Atoi(line[:length-1])
			if err != nil {
				log.Fatal(err)
			}
			y = 0
			continue
		}
		// If there are multiple spaces in line, then we are processing
		// a tree
		fields := strings.Split(line, " ")
		if len(fields) != 1 {
			trees = append(trees, parseTree(fields))
		}
		// When we reach this point, we are parsing present
		for i := range line {
			if line[i] == '#' {
				presents[presentIndex] = append(
					presents[presentIndex],
					pos{y: y, x: i},
				)
			}
		}
		y++
	}
	return presents, trees
}
