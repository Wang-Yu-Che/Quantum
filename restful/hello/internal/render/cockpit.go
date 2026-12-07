package render

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const size = 100

var (
	grid = color.Gray{Y: 51}
	mid  = color.Gray{Y: 153}
	lit  = color.Gray{Y: 255}
)

type panel struct{ *image.Gray }

func newPanel() panel {
	return panel{image.NewGray(image.Rect(0, 0, size, size))}
}

func (p panel) text(x, y int, label string, shade color.Gray) {
	drawer := font.Drawer{
		Dst: p.Gray, Src: image.NewUniform(shade), Face: basicfont.Face7x13,
		Dot: fixed.P(x-len(label)*7/2, y),
	}
	drawer.DrawString(label)
}

func (p panel) line(x0, y0, x1, y1 int, shade color.Gray) {
	steps := max(abs(x1-x0), abs(y1-y0), 1)
	for i := 0; i <= steps; i++ {
		p.SetGray(x0+(x1-x0)*i/steps, y0+(y1-y0)*i/steps, shade)
	}
}

func abs(value int) int {
	return max(value, -value)
}

func (p panel) png() ([]byte, error) {
	var result bytes.Buffer
	err := png.Encode(&result, p.Gray)
	return result.Bytes(), err
}

func Ring(label string, percent float64) ([]byte, error) {
	p := newPanel()
	for y := 5; y < 95; y++ {
		for x := 5; x < 95; x++ {
			dx, dy := float64(x-50), float64(y-50)
			radius := math.Hypot(dx, dy)
			if radius < 37 || radius > 43 {
				continue
			}
			angle := math.Mod(math.Atan2(dx, -dy)+2*math.Pi, 2*math.Pi)
			shade := grid
			if angle < 2*math.Pi*percent/100 {
				shade = mid
				if percent >= 85 {
					shade = lit
				}
			}
			p.SetGray(x, y, shade)
		}
	}
	for _, point := range [][4]int{{1, 50, 5, 50}, {95, 50, 99, 50}, {50, 1, 50, 5}, {50, 95, 50, 99}} {
		p.line(point[0], point[1], point[2], point[3], mid)
	}
	p.text(50, 45, label, mid)
	p.text(50, 62, fmt.Sprintf("%.0f%%", percent), lit)
	return p.png()
}

func Sparkline(history []float64) ([]byte, error) {
	p := newPanel()
	p.text(50, 13, "CPU TREND", lit)
	for y := 22; y <= 82; y += 15 {
		p.line(5, y, 94, y, grid)
	}
	for x := 5; x <= 94; x += 11 {
		p.line(x, 22, x, 82, grid)
	}
	if len(history) < 2 {
		p.text(50, 56, "WAITING", mid)
	} else {
		lastX, lastY := 5, 82-int(history[0]*.6)
		for i, value := range history[1:] {
			x, y := 5+89*(i+1)/(len(history)-1), 82-int(value*.6)
			p.line(lastX, lastY, x, y, lit)
			p.line(lastX, lastY+1, x, y+1, mid)
			lastX, lastY = x, y
		}
		p.text(50, 97, fmt.Sprintf("%d x 1MIN", len(history)), mid)
	}
	return p.png()
}

func Container(status string, cpu, memory *float64) ([]byte, error) {
	p := newPanel()
	for _, x := range []int{2, 97} {
		p.line(x, 10, x, 90, grid)
	}
	if status != "RUNNING" {
		for degree := range 360 {
			angle := float64(degree) * math.Pi / 180
			p.SetGray(50+int(math.Round(16*math.Cos(angle))), 40+int(math.Round(16*math.Sin(angle))), mid)
		}
		p.line(42, 32, 58, 48, lit)
		p.line(58, 32, 42, 48, lit)
		p.text(50, 77, status, lit)
		return p.png()
	}
	p.meter(25, "CPU", cpu)
	p.meter(59, "RAM", memory)
	return p.png()
}

func (p panel) meter(y int, label string, percent *float64) {
	value := "--"
	filled := 0
	if percent != nil {
		value = fmt.Sprintf("%.0f%%", *percent)
		filled = int(math.Round(min(*percent, 100) / 10))
	}
	p.text(22, y, label, mid)
	p.text(72, y, value, lit)
	for i := range 10 {
		shade := grid
		if i < filled {
			shade = lit
		}
		for row := y + 6; row < y+15; row++ {
			p.line(10+i*8, row, 15+i*8, row, shade)
		}
	}
}
