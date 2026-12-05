package main

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
)

var background = color.RGBA{25, 50, 60, 255}
var boundary = color.RGBA{0, 95, 84, 255}
var right = color.RGBA{99, 193, 50, 255}
var wrong = color.RGBA{255, 0, 0, 255}

type animation struct {
	filepath         string
	filenum, counter int
	image            *image.RGBA
}

func NewAnimation(width, height int, filepath string) animation {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	animation := animation{
		filepath: filepath,
		image:    img,
	}
	draw.Draw(img, img.Bounds(), &image.Uniform{background}, image.Point{}, draw.Src)
	return animation
}

func (a *animation) DrawPoint(x, y int, col color.RGBA) {
	a.image.Set(x, y, col)
}

func (a *animation) Save(skip int) error {
	defer func() { a.counter++ }()
	if a.counter%skip != 0 {
		return nil
	}
	file, err := os.Create(fmt.Sprintf("%s/%06d.png", a.filepath, a.filenum))
	a.filenum++
	if err != nil {
		return err
	}
	defer file.Close()
	w := bufio.NewWriter(file)
	err = png.Encode(w, a.image)
	if err != nil {
		return err
	}
	return w.Flush()
}
