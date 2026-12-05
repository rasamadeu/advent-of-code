package main

import (
	"advent-of-code-2025/day9/queue"
	"image"
	"image/draw"
	"log"
	"math"
	"math/rand"
)

const (
	INSIDE          = true
	OUTSIDE         = false
	counterBoundary = 10
	counterFill     = 500
)

type grid struct {
	width, height int
	// Coordinate compression lists
	x, y map[int]int
	// Table stores compressed coordinates
	table [][]bool
	image animation
}

// Access using the actual coordinates, that are mapped to the compressed ones
func (g grid) Pos(x, y int) *bool {
	return &g.table[g.y[y]][g.x[x]]
}

// The boundaries are built using the compressed coordinates
func (g *grid) getBoundaries(points []point) {
	g.image.counter = 0
	previous := points[0]
	for _, point := range append(points[1:], points[0]) {
		vertical := point.x-previous.x == 0
		coord := g.y[point.y]
		start := g.x[min(point.x, previous.x)]
		stop := g.x[max(point.x, previous.x)]
		if vertical {
			coord = g.x[point.x]
			start = g.y[min(point.y, previous.y)]
			stop = g.y[max(point.y, previous.y)]
		}
		for ; start <= stop; start++ {
			x, y := start, coord
			if vertical {
				x, y = y, x
			}
			g.table[y][x] = INSIDE
			g.image.DrawPoint(x, y, boundary)
			if err := g.image.Save(counterBoundary); err != nil {
				log.Fatal(err)
			}
		}
		previous = point
	}
}

func (g *grid) containsRectangle(r rectangle) bool {
	xmin := g.x[min(r.v1.x, r.v2.x)]
	ymin := g.y[min(r.v1.y, r.v2.y)]
	xmax := g.x[max(r.v1.x, r.v2.x)]
	ymax := g.y[max(r.v1.y, r.v2.y)]
	points := []point{}
	draw := func(points []point, valid bool) {
		// Store the current image
		// tmp := image.NewRGBA(g.image.image.Rect)
		// draw.Draw(tmp, g.image.image.Bounds(), g.image.image, image.Point{}, draw.Src)
		col := wrong
		n := 1
		skip := 400
		if valid {
			col = right
			n = 30
			skip = 10
		}
		for _, point := range points {
			g.image.DrawPoint(point.x, point.y, col)
			// Draw rectangle countour with 200 step
			g.image.Save(skip)
		}
		// Draw Final Rectangle
		if valid {
			draw.Draw(g.image.image, image.Rect(xmin, ymin, xmax, ymax), &image.Uniform{right}, image.Point{}, draw.Src)
		}
		for range n {
			g.image.Save(1)
		}
		// g.image.image = tmp
		// g.image.Save(1)
	}
	for x := xmin; x <= xmax; x++ {
		if !g.table[ymin][x] || !g.table[ymax][x] {
			draw(points, false)
			return false
		}
		points = append(points, point{x: x, y: ymin})
		points = append(points, point{x: x, y: ymax})
	}
	for y := ymin; y <= ymax; y++ {
		if !g.table[y][xmin] || !g.table[y][xmax] {
			draw(points, false)
			return false
		}
		points = append(points, point{x: xmin, y: y})
		points = append(points, point{x: xmax, y: y})
	}
	draw(points, true)
	return true
}

// Check if point is within loop, excluding the boundary itself
func (g grid) contains(x, y int) bool {
	if g.table[y][x] {
		return false
	}
	distances := map[int]struct {
		coord, start, stop int
	}{
		LEFT:  {coord: y, start: 0, stop: x},
		RIGHT: {coord: y, start: x + 1, stop: g.width},
		UP:    {coord: x, start: 0, stop: y},
		DOWN:  {coord: x, start: y + 1, stop: g.height},
	}
	minimum := math.MaxInt
	var choice int
	for dir, cond := range distances {
		if delta := cond.stop - cond.start; minimum > delta {
			choice = dir
			minimum = delta
		}
	}
	crosses := 0
	cond := distances[choice]
	for i := cond.start; i < cond.stop; i++ {
		if choice == LEFT || choice == RIGHT {
			if g.table[cond.coord][i] {
				crosses++
			}
		} else {
			if g.table[i][cond.coord] {
				crosses++
			}
		}
	}
	inside := crosses%2 == 1
	return inside
}

// Flood Fill
func (g *grid) fill() {
	g.image.counter = 0
	x, y := rand.Intn(g.width), rand.Intn(g.height)
	for !g.contains(x, y) {
		x, y = rand.Intn(g.width), rand.Intn(g.height)
	}
	points := queue.New[point]()
	points.Push(point{x: x, y: y})
	// We don't need to check limits of grid, because
	// we never travel to included tiles
	for points.Len() != 0 {
		current := points.Pop()
		for i := -1; i <= 1; i++ {
			y = current.y + i
			for j := -1; j <= 1; j++ {
				x = current.x + j
				if g.table[y][x] {
					continue
				}
				points.Push(point{x: x, y: y})
				g.table[y][x] = INSIDE
				g.image.DrawPoint(x, y, boundary)
				if err := g.image.Save(counterFill); err != nil {
					log.Fatal(err)
				}
			}
		}
	}
}

func getGrid(x, y map[int]int, points []point) grid {
	g := grid{
		width:  len(x)*2 - 1,
		height: len(y)*2 - 1,
		x:      x,
		y:      y,
	}
	g.image = NewAnimation(g.width, g.height, "./gif")
	g.table = make([][]bool, g.height)
	if err := g.image.Save(1); err != nil {
		log.Fatal(err)
	}
	for i := range g.table {
		g.table[i] = make([]bool, g.width)
	}
	g.getBoundaries(points)
	g.fill()
	return g
}
