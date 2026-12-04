package logic

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"time"
	_ "time/tzdata"
)

type WidgetPeriod struct {
	Text    string `json:"text"`
	Percent string `json:"percent"`
	Bar     []byte `json:"bar"`
}

var shanghai = func() *time.Location {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		panic(err)
	}
	return location
}()

func WidgetProgress(now time.Time) (map[string]WidgetPeriod, error) {
	now = now.In(shanghai)
	year, month, day := now.Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, shanghai)
	monday := today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
	monthStart := time.Date(year, month, 1, 0, 0, 0, 0, shanghai)
	yearStart := time.Date(year, time.January, 1, 0, 0, 0, 0, shanghai)

	periods := []struct {
		key, label string
		start, end time.Time
	}{
		{"day", "今日", today, today.AddDate(0, 0, 1)},
		{"week", "本周", monday, monday.AddDate(0, 0, 7)},
		{"month", "本月", monthStart, monthStart.AddDate(0, 1, 0)},
		{"year", "今年", yearStart, yearStart.AddDate(1, 0, 0)},
	}

	response := make(map[string]WidgetPeriod, len(periods))
	for _, period := range periods {
		percent := 100 * float64(now.Sub(period.start)) / float64(period.end.Sub(period.start))
		bar, err := widgetBar(percent)
		if err != nil {
			return nil, err
		}
		response[period.key] = WidgetPeriod{
			Text:    period.label + "\n剩余 " + formatRemaining(period.end.Sub(now)),
			Percent: fmt.Sprintf("%.1f%%", percent),
			Bar:     bar,
		}
	}
	return response, nil
}

func formatRemaining(remaining time.Duration) string {
	if remaining < time.Minute {
		return "不到1分"
	}
	hours := int(remaining / time.Hour)
	if hours < 24 {
		minutes := int(remaining/time.Minute) % 60
		return fmt.Sprintf("%d小时%d分", hours, minutes)
	}
	return fmt.Sprintf("%d天%d小时", hours/24, hours%24)
}

func widgetBar(percent float64) ([]byte, error) {
	const width, height, radius = 100, 20, 4
	bar := image.NewNRGBA(image.Rect(0, 0, width, height))
	filled := int(math.Round(percent))

	for y := 0; y < height; y++ {
		dy := float64(y) + 0.5 - height/2
		for x := 0; x < width; x++ {
			px := float64(x) + 0.5
			dx := max(radius-px, px-(width-radius), 0)
			if dx*dx+dy*dy > radius*radius {
				continue
			}
			shade := uint8(68)
			if x < filled {
				shade = 244
			}
			bar.SetNRGBA(x, y, color.NRGBA{R: shade, G: shade, B: shade, A: 255})
		}
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, bar); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
