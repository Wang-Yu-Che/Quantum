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
	return cachedPNG("temperature/"+label, func() *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
		drawWeatherText(img, label, 50, 77, 48, 255)
		return img
	})
}

func WeatherChart(points [7]ForecastPoint) ([4][]byte, error) {
	var result [4][]byte
	chart := image.NewNRGBA(image.Rect(0, 0, 400, 100))
	highMin, highMax, lowMin, lowMax := points[0].High, points[0].High, points[0].Low, points[0].Low
	for _, point := range points {
		highMin, highMax = min(highMin, point.High), max(highMax, point.High)
		lowMin, lowMax = min(lowMin, point.Low), max(lowMax, point.Low)
	}
	var highY, lowY [7]float64
	xPosition := func(i int) float64 { return 28 + 57*float64(i) }
	for i, point := range points {
		icon, err := png.Decode(bytes.NewReader(point.Icon))
		if err != nil {
			return result, err
		}
		x := int(xPosition(i))
		xdraw.BiLinear.Scale(chart, image.Rect(x-17, 0, x+17, 34), icon, icon.Bounds(), xdraw.Over, nil)
		highY[i] = 58 - 14*float64(point.High-highMin)/float64(max(1, highMax-highMin))
		lowY[i] = 78 - 8*float64(point.Low-lowMin)/float64(max(1, lowMax-lowMin))
	}
	for i := 1; i < len(points); i++ {
		stroke(chart, xPosition(i-1), highY[i-1], xPosition(i), highY[i], 2, 255)
		dx, dy := xPosition(i)-xPosition(i-1), lowY[i]-lowY[i-1]
		length := math.Hypot(dx, dy)
		for start := 0.0; start < length; start += 7 {
			end := min(start+4, length)
			stroke(chart, xPosition(i-1)+dx*start/length, lowY[i-1]+dy*start/length, xPosition(i-1)+dx*end/length, lowY[i-1]+dy*end/length, 1.5, 153)
		}
	}
	for i, point := range points {
		x := xPosition(i)
		dot(chart, x, highY[i], 2.5, 255)
		dot(chart, x, lowY[i], 2, 153)
		drawWeatherText(chart, fmt.Sprintf("%d°", point.High), int(x), int(highY[i])-5, 15, 255)
		drawWeatherText(chart, fmt.Sprintf("%d°", point.Low), int(x), int(lowY[i])+16, 15, 187)
	}
	for i := range result {
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, chart.SubImage(image.Rect(i*100, 0, (i+1)*100, 100))); err != nil {
			return result, err
		}
		result[i] = buffer.Bytes()
	}
	return result, nil
}

func drawWeatherText(img *image.NRGBA, text string, x, baseline, size int, shade uint8) {
	face, err := opentype.NewFace(numberFont, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return
	}
	defer face.Close()
	drawer := font.Drawer{Dst: img, Src: image.NewUniform(color.Gray{Y: shade}), Face: face}
	drawer.Dot = fixed.P(x-drawer.MeasureString(text).Ceil()/2, baseline)
	drawer.DrawString(text)
}
