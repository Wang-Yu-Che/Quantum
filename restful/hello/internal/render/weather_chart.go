package render

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type ForecastPoint struct {
	Icon      []byte
	High, Low int
}

func WeatherTemperature(label string) ([]byte, error) {
	return cachedPNG("temperature-geometric-tall/"+label, func() *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
		glyphs := make([]temperatureGlyph, 0, len(label))
		width := 0
		for _, char := range label {
			glyph, ok := temperatureGlyphs[char]
			if !ok {
				drawWeatherText(img, label, 50, 78, 40, 255)
				return img
			}
			glyphs = append(glyphs, glyph)
			width += glyph.width + 1
		}
		if width == 0 {
			return img
		}
		width-- // Only the gaps between characters contribute to the width.
		const height = 18
		pitch := max(1, min(4, 96/width, 84/height))
		dotSize := max(1, pitch-1)
		originX := (100 - width*pitch) / 2
		originY := (100 - height*pitch) / 2
		white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		for _, glyph := range glyphs {
			for _, stroke := range glyph.strokes {
				for y := stroke.Min.Y; y < stroke.Max.Y; y++ {
					for x := stroke.Min.X; x < stroke.Max.X; x++ {
						for dy := 0; dy < dotSize; dy++ {
							for dx := 0; dx < dotSize; dx++ {
								img.SetNRGBA(originX+x*pitch+dx, originY+y*pitch+dy, white)
							}
						}
					}
				}
			}
			originX += (glyph.width + 1) * pitch
		}
		return img
	})
}

type temperatureGlyph struct {
	width   int
	strokes []image.Rectangle
}

// Geometric numerals constructed from horizontal, vertical and stepped strokes.
// Each stroke occupies whole cells, so the matrix stays crisp at any dot pitch.
var temperatureGlyphs = func() map[rune]temperatureGlyph {
	top := image.Rect(2, 0, 11, 2)
	middle := image.Rect(2, 8, 11, 10)
	bottom := image.Rect(2, 16, 11, 18)
	upperLeft := image.Rect(0, 2, 2, 8)
	upperRight := image.Rect(11, 2, 13, 8)
	lowerLeft := image.Rect(0, 10, 2, 16)
	lowerRight := image.Rect(11, 10, 13, 16)
	digit := func(strokes ...image.Rectangle) temperatureGlyph {
		return temperatureGlyph{width: 13, strokes: strokes}
	}
	minus := temperatureGlyph{width: 6, strokes: []image.Rectangle{image.Rect(0, 8, 6, 10)}}
	return map[rune]temperatureGlyph{
		'0': digit(top, upperLeft, upperRight, lowerLeft, lowerRight, bottom,
			image.Rect(0, 8, 2, 10), image.Rect(11, 8, 13, 10)),
		'1': {width: 7, strokes: []image.Rectangle{image.Rect(0, 0, 4, 2), image.Rect(2, 2, 7, 4), image.Rect(5, 4, 7, 18)}},
		'2': digit(top, upperRight, middle, lowerLeft, bottom),
		'3': digit(top, upperRight, middle, lowerRight, bottom,
			image.Rect(11, 8, 13, 10)),
		'4': digit(upperLeft, upperRight, middle, lowerRight,
			image.Rect(0, 0, 2, 2), image.Rect(11, 0, 13, 2), image.Rect(11, 8, 13, 18)),
		'5': digit(top, upperLeft, middle, lowerRight, bottom,
			image.Rect(0, 0, 2, 2)),
		'6': digit(top, upperLeft, middle, lowerLeft, lowerRight, bottom,
			image.Rect(0, 8, 2, 10)),
		'7': digit(image.Rect(0, 0, 13, 2), image.Rect(10, 2, 13, 5),
			image.Rect(8, 5, 11, 8), image.Rect(6, 8, 9, 11), image.Rect(4, 11, 7, 14), image.Rect(3, 14, 6, 18)),
		'8': digit(top, upperLeft, upperRight, middle, lowerLeft, lowerRight, bottom),
		'9': digit(top, upperLeft, upperRight, middle, lowerRight, bottom,
			image.Rect(11, 8, 13, 10)),
		'-': minus,
		'−': minus,
		'°': {width: 4, strokes: []image.Rectangle{
			image.Rect(1, 0, 3, 1), image.Rect(0, 1, 1, 4),
			image.Rect(3, 1, 4, 4), image.Rect(1, 4, 3, 5),
		}},
	}
}()

func WeatherChart(points [7]ForecastPoint) ([4][]byte, error) {
	return weatherChart(points, false, false)
}

func WeatherTrendChart(points [7]ForecastPoint) ([4][]byte, error) {
	return weatherChart(points, true, false)
}

func WeatherWideChart(points [7]ForecastPoint) ([4][]byte, error) {
	return weatherChart(points, true, true)
}

func weatherChart(points [7]ForecastPoint, nativeLabels, wide bool) ([4][]byte, error) {
	var result [4][]byte
	width := 400
	tileStarts := [4]int{0, 100, 200, 300}
	firstCenter, spacing := 28.0, 57.0
	if wide {
		width = 576
		tileStarts = [4]int{38, 198, 358, 476}
		firstCenter, spacing = 48, 80
	}
	chart := image.NewNRGBA(image.Rect(0, 0, width, 100))
	highMin, highMax, lowMin, lowMax := points[0].High, points[0].High, points[0].Low, points[0].Low
	for _, point := range points {
		highMin, highMax = min(highMin, point.High), max(highMax, point.High)
		lowMin, lowMax = min(lowMin, point.Low), max(lowMax, point.Low)
	}
	var highY, lowY [7]float64
	xPosition := func(i int) float64 { return firstCenter + spacing*float64(i) }
	for i, point := range points {
		x := int(xPosition(i))
		iconBounds := image.Rect(x-17, 0, x+17, 28)
		if nativeLabels {
			iconBounds = image.Rect(x-22, 0, x+22, 39)
		}
		if wide {
			iconBounds = image.Rect(x-9, 0, x+9, 26)
		}
		if err := drawMeteocon(chart, point.Icon, iconBounds); err != nil {
			return result, err
		}
		highY[i] = 66 - 11*float64(point.High-highMin)/float64(max(1, highMax-highMin))
		lowY[i] = 83 - 8*float64(point.Low-lowMin)/float64(max(1, lowMax-lowMin))
		if nativeLabels {
			highY[i] = 66 - 19*float64(point.High-highMin)/float64(max(1, highMax-highMin))
			lowY[i] = 96 - 20*float64(point.Low-lowMin)/float64(max(1, lowMax-lowMin))
			if wide {
				highY[i] = 59 - 29*float64(point.High-highMin)/float64(max(1, highMax-highMin))
				lowY[i] = 96 - 27*float64(point.Low-lowMin)/float64(max(1, lowMax-lowMin))
			}
		}
	}
	highStroke, lowStroke := 2.0, 1.5
	if nativeLabels {
		highStroke, lowStroke = 2.6, 2
	}
	for i := 1; i < len(points); i++ {
		stroke(chart, xPosition(i-1), highY[i-1], xPosition(i), highY[i], highStroke, 255)
		dx, dy := xPosition(i)-xPosition(i-1), lowY[i]-lowY[i-1]
		length := math.Hypot(dx, dy)
		for start := 0.0; start < length; start += 7 {
			end := min(start+4, length)
			stroke(chart, xPosition(i-1)+dx*start/length, lowY[i-1]+dy*start/length, xPosition(i-1)+dx*end/length, lowY[i-1]+dy*end/length, lowStroke, 153)
		}
	}
	for i, point := range points {
		x := xPosition(i)
		dot(chart, x, highY[i], 2.5, 255)
		dot(chart, x, lowY[i], 2, 153)
		if !nativeLabels {
			drawWeatherText(chart, fmt.Sprintf("%d°", point.High), int(x), 49, 17, 255)
			drawWeatherText(chart, fmt.Sprintf("%d°", point.Low), int(x), 99, 16, 187)
		}
	}
	for i := range result {
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, chart.SubImage(image.Rect(tileStarts[i], 0, tileStarts[i]+100, 100))); err != nil {
			return result, err
		}
		result[i] = buffer.Bytes()
	}
	return result, nil
}

func drawMeteocon(dst *image.NRGBA, data []byte, target image.Rectangle) error {
	icon, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	bounds := icon.Bounds()
	ink := image.Rectangle{}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := icon.At(x, y).RGBA()
			if alpha > 0 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if ink.Empty() {
		return nil
	}
	scale := min(float64(target.Dx())/float64(ink.Dx()), float64(target.Dy())/float64(ink.Dy()))
	width, height := int(float64(ink.Dx())*scale), int(float64(ink.Dy())*scale)
	x, y := target.Min.X+(target.Dx()-width)/2, target.Min.Y+(target.Dy()-height)/2
	xdraw.BiLinear.Scale(dst, image.Rect(x, y, x+width, y+height), icon, ink, xdraw.Over, nil)
	return nil
}

func WeatherFitIcon(data []byte, size int) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	if err := drawMeteocon(img, data, image.Rect(2, 2, size-2, size-2)); err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	err := png.Encode(&buffer, img)
	return buffer.Bytes(), err
}

func WeatherNamedIcon(name string, size int) ([]byte, error) {
	data, err := weatherIcons.ReadFile("meteocons/" + name + ".png")
	if err != nil {
		return nil, err
	}
	return WeatherFitIcon(data, size)
}

func WeatherSmallIcons(first, second string) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, 24, 56))
	for i, name := range []string{first, second} {
		data, err := weatherIcons.ReadFile("meteocons/" + name + ".png")
		if err != nil {
			return nil, err
		}
		if err := drawMeteocon(img, data, image.Rect(1, i*28+3, 23, i*28+25)); err != nil {
			return nil, err
		}
	}
	var buffer bytes.Buffer
	err := png.Encode(&buffer, img)
	return buffer.Bytes(), err
}

func drawWeatherText(img *image.NRGBA, text string, x, baseline, size int, shade uint8) {
	face, err := opentype.NewFace(numberFont, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return
	}
	defer face.Close()
	drawer := font.Drawer{Dst: img, Src: image.NewUniform(color.Gray{Y: shade}), Face: face}
	width := drawer.MeasureString(text).Ceil()
	left := max(img.Bounds().Min.X, min(x-width/2, img.Bounds().Max.X-width))
	drawer.Dot = fixed.P(left, baseline)
	drawer.DrawString(text)
}

// WeatherCalendarIcons groups seven evenly spaced icons into four widget tiles.
func WeatherCalendarIcons(points [7]ForecastPoint) ([4][]byte, error) {
	return weatherCalendarIcons(points, false, false)
}

// WeatherCalendarLowIcons also draws the minimum temperature at 55% brightness.
func WeatherCalendarLowIcons(points [7]ForecastPoint) ([4][]byte, error) {
	return weatherCalendarIcons(points, true, false)
}

// WeatherCalendarTiles draws the icon and both temperature rows in the same bitmap.
func WeatherCalendarTiles(points [7]ForecastPoint) ([4][]byte, error) {
	return weatherCalendarIcons(points, true, true)
}

func weatherCalendarIcons(points [7]ForecastPoint, includeLow, includeHigh bool) ([4][]byte, error) {
	var result [4][]byte
	tileStarts := [4]int{48, 200, 352, 476}
	for tile, start := range tileStarts {
		img := image.NewNRGBA(image.Rect(0, 0, 100, 48))
		for i, point := range points {
			center := 60 + 76*i - start
			if center < 12 || center > 88 {
				continue
			}
			if err := drawMeteocon(img, point.Icon, image.Rect(center-12, 8, center+12, 40)); err != nil {
				return result, err
			}
		}
		// Keep the small monochrome icons legible after display quantization.
		height := 48
		if includeLow {
			height = 100
		}
		bold := image.NewNRGBA(image.Rect(0, 0, 100, height))
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				alpha := max(img.NRGBAAt(x, y).A, img.NRGBAAt(x-1, y).A, img.NRGBAAt(x+1, y).A,
					img.NRGBAAt(x, y-1).A, img.NRGBAAt(x, y+1).A)
				bold.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: alpha})
			}
		}
		if includeLow {
			for i, point := range points {
				center := 60 + 76*i - start
				if center >= 12 && center <= 88 {
					if includeHigh {
						drawWeatherText(bold, fmt.Sprintf("%d°", point.High), center, 71, 20, 255)
					}
					drawWeatherText(bold, fmt.Sprintf("%d°", point.Low), center, 99, 20, 140)
				}
			}
		}
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, bold); err != nil {
			return result, err
		}
		result[tile] = buffer.Bytes()
	}
	return result, nil
}

// WeatherHeatmapTiles displays the daily low-to-high range on one shared scale.
func WeatherHeatmapTiles(points [7]ForecastPoint) ([4][]byte, error) {
	var result [4][]byte
	minimum, maximum := points[0].Low, points[0].High
	for _, point := range points {
		minimum = min(minimum, point.Low)
		maximum = max(maximum, point.High)
	}
	const rows = 16
	rowFor := func(temperature int) int {
		if maximum == minimum {
			return rows / 2
		}
		return int(math.Round(float64(maximum-temperature) * (rows - 1) / float64(maximum-minimum)))
	}
	const dotSize = 5
	const rowPitch = 6
	const columnPitch = 8
	tileStarts := [4]int{43, 199, 355, 476}
	centers := [7]int{54, 132, 210, 288, 366, 444, 522}
	for tile, start := range tileStarts {
		img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
		for i, center := range centers {
			x := center - start
			if x < 11 || x > 89 {
				continue
			}
			highRow, lowRow := rowFor(points[i].High), rowFor(points[i].Low)
			for row := 0; row < rows; row++ {
				shade := uint8(34)
				if row >= highRow && row <= lowRow {
					shade = 221
				}
				fill := color.NRGBA{R: shade, G: shade, B: shade, A: 255}
				for column := 0; column < 3; column++ {
					left, top := x-10+column*columnPitch, 2+row*rowPitch
					for dy := 0; dy < dotSize; dy++ {
						for dx := 0; dx < dotSize; dx++ {
							img.SetNRGBA(left+dx, top+dy, fill)
						}
					}
				}
			}
		}
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, img); err != nil {
			return result, err
		}
		result[tile] = buffer.Bytes()
	}
	return result, nil
}
