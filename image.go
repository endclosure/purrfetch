package main

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"strconv"
	"strings"
)

const monoRamp = " .:-=+*#%@"

type pixel struct {
	r, g, b, a uint8
}

func imageLogo(path string, width int, useColor bool) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("logo: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("logo %s: %w", path, err)
	}

	lines := halfblockLines(img, width, useColor)
	if len(lines) == 0 {
		return nil, fmt.Errorf("logo %s: empty image", path)
	}
	return lines, nil
}

func halfblockLines(img image.Image, width int, useColor bool) []string {
	bounds := img.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return nil
	}

	if width <= 0 {
		width = 32
	}
	if width > 200 {
		width = 200
	}

	pixelHeight := int(math.Round(float64(bounds.Dy()) * float64(width) / float64(bounds.Dx())))
	if pixelHeight < 2 {
		pixelHeight = 2
	}
	if pixelHeight%2 != 0 {
		pixelHeight++
	}

	rows := pixelHeight / 2
	lines := make([]string, 0, rows)
	for row := 0; row < rows; row++ {
		var line strings.Builder
		for x := 0; x < width; x++ {
			top := samplePixel(img, bounds, x, row*2, width, pixelHeight)
			bottom := samplePixel(img, bounds, x, row*2+1, width, pixelHeight)
			line.WriteString(imageCell(top, bottom, useColor))
		}
		if useColor {
			line.WriteString("\x1b[0m")
		}
		lines = append(lines, line.String())
	}
	return lines
}

func samplePixel(img image.Image, bounds image.Rectangle, x, y, width, height int) pixel {
	x0 := bounds.Min.X + x*bounds.Dx()/width
	x1 := bounds.Min.X + (x+1)*bounds.Dx()/width
	y0 := bounds.Min.Y + y*bounds.Dy()/height
	y1 := bounds.Min.Y + (y+1)*bounds.Dy()/height
	if x1 <= x0 {
		x1 = x0 + 1
	}
	if y1 <= y0 {
		y1 = y0 + 1
	}

	stepX := (x1 - x0 + 8) / 9
	stepY := (y1 - y0 + 8) / 9
	if stepX < 1 {
		stepX = 1
	}
	if stepY < 1 {
		stepY = 1
	}

	var sumR, sumG, sumB, sumA, count uint64
	for py := y0; py < y1; py += stepY {
		for px := x0; px < x1; px += stepX {
			r, g, b, a := img.At(px, py).RGBA()
			sumR += uint64(r)
			sumG += uint64(g)
			sumB += uint64(b)
			sumA += uint64(a)
			count++
		}
	}
	if count == 0 || sumA == 0 {
		return pixel{}
	}

	r := sumR / count * 0xffff / (sumA / count)
	g := sumG / count * 0xffff / (sumA / count)
	b := sumB / count * 0xffff / (sumA / count)
	if r > 0xffff {
		r = 0xffff
	}
	if g > 0xffff {
		g = 0xffff
	}
	if b > 0xffff {
		b = 0xffff
	}
	return pixel{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(sumA / count >> 8)}
}

func imageCell(top, bottom pixel, useColor bool) string {
	topOn := top.a >= 128
	bottomOn := bottom.a >= 128

	if !useColor {
		if !topOn && !bottomOn {
			return " "
		}
		sum, count := 0.0, 0.0
		if topOn {
			sum += luminance(top)
			count++
		}
		if bottomOn {
			sum += luminance(bottom)
			count++
		}
		index := int(sum/count/255*float64(len(monoRamp)-1) + 0.5)
		if index < 0 {
			index = 0
		}
		if index >= len(monoRamp) {
			index = len(monoRamp) - 1
		}
		return string(monoRamp[index])
	}

	switch {
	case topOn && bottomOn:
		return fgCell(top) + bgCell(bottom) + "▀"
	case topOn:
		return "\x1b[49m" + fgCell(top) + "▀"
	case bottomOn:
		return "\x1b[49m" + fgCell(bottom) + "▄"
	}
	return "\x1b[0m "
}

func fgCell(p pixel) string {
	return "\x1b[38;2;" + strconv.Itoa(int(p.r)) + ";" + strconv.Itoa(int(p.g)) + ";" + strconv.Itoa(int(p.b)) + "m"
}

func bgCell(p pixel) string {
	return "\x1b[48;2;" + strconv.Itoa(int(p.r)) + ";" + strconv.Itoa(int(p.g)) + ";" + strconv.Itoa(int(p.b)) + "m"
}

func luminance(p pixel) float64 {
	return 0.2126*float64(p.r) + 0.7152*float64(p.g) + 0.0722*float64(p.b)
}
