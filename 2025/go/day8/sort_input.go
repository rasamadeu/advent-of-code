package main

import (
	"bufio"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	C20   = 190
	C1000 = 499500
)

type box struct {
	x, y, z float64
}

func GetBoxes(path string) []box {
	file, _ := os.Open(path)
	scanner := bufio.NewScanner(file)
	boxes := []box{}
	for scanner.Scan() {
		pos := strings.Split(scanner.Text(), ",")
		x, _ := strconv.Atoi(pos[0])
		y, _ := strconv.Atoi(pos[1])
		z, _ := strconv.Atoi(pos[2])
		boxes = append(boxes, box{x: float64(x), y: float64(y), z: float64(z)})
	}
	return boxes
}

type pair struct {
	i, j     int
	distance float64
}

type orderedPairs []pair

func GetOrderedPairs(boxes []box) orderedPairs {
	pairs := make(orderedPairs, 0, C20)
	nBoxes := len(boxes)
	for i := range nBoxes - 1 {
		for j := i + 1; j < nBoxes; j++ {
			d := math.Sqrt((boxes[i].x-boxes[j].x)*(boxes[i].x-boxes[j].x) +
				(boxes[i].y-boxes[j].y)*(boxes[i].y-boxes[j].y) +
				(boxes[i].z-boxes[j].z)*(boxes[i].z-boxes[j].z))
			pairs = append(pairs, pair{i: i, j: j, distance: d})
		}
	}
	slices.SortFunc(pairs, func(p, q pair) int {
		return int(p.distance) - int(q.distance)
	})
	return pairs
}
