package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type point struct{ x, y int }

// We store the coordinates with 2x factor because we want to
// handle gaps in the structure such as:
//
// ###    ###      without 2x       with 2x
// # #    # #                       ### ###
// # ###### #  -->	 ####      -->  # # # #
// #        #		 ####           # ### #
// #        #		 ####           #     #
// ##########                       #######
//
// If we use normal compression, we cant detect the gap using the grid
func getCoordinateMap(coords []int) map[int]int {
	slices.Sort(coords)
	coordMap := make(map[int]int, len(coords))
	i := 0
	for _, x := range coords {
		if _, ok := coordMap[x]; !ok {
			coordMap[x] = i * 2
			i++
		}
	}
	return coordMap
}

func getPoints(path string) ([]point, map[int]int, map[int]int) {
	file, _ := os.Open(path)
	scanner := bufio.NewScanner(file)
	points := []point{}
	xList, yList := []int{}, []int{}
	for scanner.Scan() {
		coords := strings.Split(scanner.Text(), ",")
		x, _ := strconv.Atoi(coords[0])
		y, _ := strconv.Atoi(coords[1])
		xList = append(xList, x)
		yList = append(yList, y)
		points = append(points, point{x: x, y: y})
	}
	return points, getCoordinateMap(xList), getCoordinateMap(yList)
}

const (
	LEFT = iota
	RIGHT
	UP
	DOWN
)

type rectangle struct{ v1, v2 point }

func (r rectangle) getCorners() [2]point {
	return [2]point{
		{x: r.v1.x, y: r.v2.y},
		{x: r.v2.x, y: r.v1.y},
	}
}

func (r rectangle) getArea() float64 {
	area := (math.Abs(float64(r.v1.x-r.v2.x)) + 1) * (math.Abs(float64(r.v1.y-r.v2.y)) + 1)
	return area
}

func main() {
	points, x, y := getPoints("./input.dat")
	g := getGrid(x, y, points)

	candidates := []rectangle{}
	rect := rectangle{v1: points[0], v2: points[1]}
	for i := 2; i < len(points)-1; i++ {
		current := rectangle{v1: points[i]}
		for j := i + 1; j < len(points); j++ {
			current.v2 = points[j]
			if current.getArea() > rect.getArea() {
				rect = current
			}
			corners := current.getCorners()
			valid := true
			for _, corner := range corners {
				if !*g.Pos(corner.x, corner.y) {
					valid = false
					break
				}
			}
			if valid {
				candidates = append(candidates, current)
			}
		}
	}
	fmt.Printf("%v: %.f\n", rect, rect.getArea())

	// Second part solution
	slices.SortFunc(candidates, func(l, r rectangle) int {
		return int(r.getArea() - l.getArea())
	})
	for _, rec := range candidates {
		if g.containsRectangle(rec) {
			fmt.Printf("%v: %.f\n", rec, rec.getArea())
			break
		}
	}
}
