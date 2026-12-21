package render

import (
	"embed"
	"strconv"
)

//go:embed meteocons/*.png
var weatherIcons embed.FS

func WeatherIcon(code string) ([]byte, error) {
	n, _ := strconv.Atoi(code)
	name := "not-available"
	switch {
	case n == 100:
		name = "clear-day"
	case n == 150:
		name = "clear-night"
	case n == 101:
		name = "cloudy"
	case n >= 102 && n <= 103:
		name = "partly-cloudy-day"
	case n >= 151 && n <= 153:
		name = "partly-cloudy-night"
	case n == 104:
		name = "overcast"
	case n == 304:
		name = "hail"
	case n == 302 || n == 303:
		name = "thunderstorms"
	case n == 305 || n == 309:
		name = "drizzle"
	case n >= 300 && n <= 399:
		name = "rain"
	case n == 404 || n == 405 || n == 406 || n == 456:
		name = "sleet"
	case n >= 400 && n <= 499:
		name = "snow"
	case n == 500 || n == 501 || n == 509 || n == 510 || n == 514 || n == 515:
		name = "fog"
	case n == 502 || n >= 511 && n <= 513:
		name = "haze"
	case n == 503 || n == 504 || n == 507 || n == 508:
		name = "dust"
	case n == 505 || n == 506:
		name = "wind"
	}
	return weatherIcons.ReadFile("meteocons/" + name + ".png")
}

func SunIcon(rise bool) ([]byte, error) {
	if rise {
		return weatherIcons.ReadFile("meteocons/sunrise.png")
	}
	return weatherIcons.ReadFile("meteocons/sunset.png")
}
