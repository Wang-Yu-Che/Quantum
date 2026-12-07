package render

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type RingValue struct {
	Percent int
	Warning bool
}

var shades = [3]uint8{238, 187, 136}
var pngCache = struct {
	sync.Mutex
	images map[string][]byte
}{images: make(map[string][]byte)}
var numberFont, _ = opentype.Parse(goregular.TTF)

func cachedPNG(key string, draw func() *image.NRGBA) ([]byte, error) {
	pngCache.Lock()
	image := pngCache.images[key]
	pngCache.Unlock()
	if image != nil {
		return image, nil
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, draw()); err != nil {
		return nil, err
	}
	pngCache.Lock()
	defer pngCache.Unlock()
	if len(pngCache.images) >= 256 {
		clear(pngCache.images)
	}
	pngCache.images[key] = buffer.Bytes()
	return buffer.Bytes(), nil
}

func shape(img *image.NRGBA, bounds image.Rectangle, shade uint8, contains func(float64, float64) bool) {
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			hits := 0
			for _, dy := range []float64{.125, .375, .625, .875} {
				for _, dx := range []float64{.125, .375, .625, .875} {
					if contains(float64(x)+dx, float64(y)+dy) {
						hits++
					}
				}
			}
			if hits != 0 {
				old := img.NRGBAAt(x, y)
				alpha := float64(hits) / 16
				base := float64(old.A) / 255 * (1 - alpha)
				total := base + alpha
				grey := uint8(math.Round((float64(old.R)*base + float64(shade)*alpha) / total))
				img.SetNRGBA(x, y, color.NRGBA{grey, grey, grey, uint8(math.Round(total * 255))})
			}
		}
	}
}

func dot(img *image.NRGBA, x, y, r float64, shade uint8) {
	box := image.Rect(int(x-r), int(y-r), int(math.Ceil(x+r)), int(math.Ceil(y+r))).Intersect(img.Bounds())
	shape(img, box, shade, func(px, py float64) bool { return (px-x)*(px-x)+(py-y)*(py-y) <= r*r })
}

func stroke(img *image.NRGBA, x1, y1, x2, y2, width float64, shade uint8) {
	dx, dy := x2-x1, y2-y1
	r := width / 2
	box := image.Rect(int(math.Floor(min(x1, x2)-r)), int(math.Floor(min(y1, y2)-r)),
		int(math.Ceil(max(x1, x2)+r)), int(math.Ceil(max(y1, y2)+r))).Intersect(img.Bounds())
	shape(img, box, shade, func(x, y float64) bool {
		fraction := min(1, max(0, ((x-x1)*dx+(y-y1)*dy)/(dx*dx+dy*dy)))
		sx, sy := x-x1-fraction*dx, y-y1-fraction*dy
		return sx*sx+sy*sy <= r*r
	})
}

func ring(img *image.NRGBA, radius, width float64, value RingValue, shade uint8, dashed bool) {
	begin, end := radius-width/2, radius+width/2
	box := image.Rect(int(50-end), int(50-end), int(math.Ceil(50+end)), int(math.Ceil(50+end)))
	arc := 2 * math.Pi * float64(min(100, value.Percent)) / 100
	if value.Warning {
		shade = 255
	}
	ex, ey := radius*math.Sin(arc), -radius*math.Cos(arc)
	shape(img, box, 51, func(x, y float64) bool {
		x, y = x-50, y-50
		d := x*x + y*y
		if d < begin*begin || d > end*end {
			return false
		}
		return !dashed || math.Mod(math.Atan2(x, -y)+2*math.Pi, math.Pi/6) < math.Pi/9
	})
	if value.Percent <= 0 || dashed {
		return
	}
	shape(img, box, shade, func(x, y float64) bool {
		x, y = x-50, y-50
		d := x*x + y*y
		if d >= begin*begin && d <= end*end &&
			(value.Percent >= 100 || math.Mod(math.Atan2(x, -y)+2*math.Pi, 2*math.Pi) <= arc) {
			return true
		}
		r := width / 2
		return x*x+(y+radius)*(y+radius) <= r*r || (x-ex)*(x-ex)+(y-ey)*(y-ey) <= r*r
	})
}

func ActivityRings(values [3]RingValue) ([]byte, error) {
	return cachedPNG(fmt.Sprint("activity", values), func() *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
		for i, radius := range []float64{43, 32, 21} {
			ring(img, radius, 6, values[i], shades[i], false)
		}
		dot(img, 50, 50, 2, 187)
		return img
	})
}

func LegendDots(values [3]RingValue) ([]byte, error) {
	return cachedPNG(fmt.Sprintf("legend-dots/%t/%t/%t", values[0].Warning, values[1].Warning, values[2].Warning), func() *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, 20, 100))
		for i, y := range []float64{10, 52, 94} {
			shade := shades[i]
			if values[i].Warning {
				shade = 255
			}
			dot(img, 10, y, 3, shade)
		}
		return img
	})
}

func Percentages(values [3]RingValue) ([]byte, error) {
	return cachedPNG(fmt.Sprint("percentages", values), func() *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, 92, 100))
		face, _ := opentype.NewFace(numberFont, &opentype.FaceOptions{Size: 20, DPI: 72, Hinting: font.HintingFull})
		defer face.Close()
		for i, baseline := range []int{16, 58, 99} {
			value := values[i]
			label := "—"
			if value.Percent >= 0 {
				label = fmt.Sprintf("%d%%", value.Percent)
			}
			if value.Warning {
				label = "! " + label
			}
			drawer := font.Drawer{Dst: img, Src: image.NewUniform(color.Gray{Y: 255}), Face: face}
			drawer.Dot = fixed.P(91-drawer.MeasureString(label).Ceil(), baseline)
			drawer.DrawString(label)
		}
		return img
	})
}

func StatusIcons(states [3]string) ([]byte, error) {
	return cachedPNG(fmt.Sprint("status-icons", states), func() *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, 92, 24))
		for i, status := range states {
			x := float64(12 + 33*i)
			shape(img, image.Rect(int(x-11), 1, int(x+11), 23), 170, func(px, py float64) bool {
				dx, dy := max(math.Abs(px-x)-6, 0), max(math.Abs(py-12)-6, 0)
				r := dx*dx + dy*dy
				return r >= 6 && r <= 20
			})
			if status != "" {
				symbol(img, x, 12, .52, status)
			}
		}
		return img
	})
}

func ContainerRings(cpu, ram RingValue, status string) ([]byte, error) {
	return cachedPNG(fmt.Sprintf("container/%v/%v/%s", cpu, ram, status), func() *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
		ring(img, 43, 5, cpu, shades[0], status == "STOPPED")
		ring(img, 32, 5, ram, shades[1], status == "STOPPED")
		if status != "" {
			symbol(img, 50, 50, 1, status)
		}
		if cpu.Warning || ram.Warning {
			symbol(img, 50, 66, .65, "WARNING")
		}
		return img
	})
}

func symbol(img *image.NRGBA, x, y, scale float64, status string) {
	line := func(x1, y1, x2, y2 float64) {
		stroke(img, x+x1*scale, y+y1*scale, x+x2*scale, y+y2*scale, 2.8*scale, 255)
	}
	switch status {
	case "RUNNING":
		line(-8, 0, -2, 6)
		line(-2, 6, 9, -7)
	case "RESTARTING":
		var lastX, lastY float64
		for i := range 16 {
			angle := float64(i) * math.Pi / 9
			nx, ny := 8*math.Cos(angle), 8*math.Sin(angle)
			if i != 0 {
				line(lastX, lastY, nx, ny)
			}
			lastX, lastY = nx, ny
		}
		line(lastX, lastY, lastX-5, lastY)
		line(lastX, lastY, lastX, lastY-5)
	default:
		line(0, -8, 0, 2)
		dot(img, x, y+7*scale, 1.5*scale, 255)
	}
}
