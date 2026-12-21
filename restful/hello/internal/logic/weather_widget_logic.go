package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"Quantum/restful/hello/internal/config"
	"Quantum/restful/hello/internal/render"
	"Quantum/restful/hello/internal/svc"
	"Quantum/restful/hello/internal/types"
)

var (
	ErrWeatherLocation    = errors.New("weather location is required")
	ErrWeatherUnavailable = errors.New("weather service unavailable")
	weatherHTTP           = &http.Client{
		Timeout: 2500 * time.Millisecond,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
)

type WeatherWidgetLogic struct {
	ctx      context.Context
	settings *config.WeatherConfig
}

func NewWeatherWidgetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WeatherWidgetLogic {
	return &WeatherWidgetLogic{ctx: ctx, settings: svcCtx.Config.Weather}
}

type weatherNow struct {
	ObsTime, Temp, FeelsLike, Icon, Text, WindDir, WindScale, Humidity, Precip, Pressure, Vis string
}

type weatherDaily struct {
	FxDate, Sunrise, Sunset, TempMax, TempMin, IconDay, TextDay, IconNight, TextNight string
	WindDirDay, WindScaleDay, Humidity, Precip, UVIndex                               string
}

type weatherResponse struct {
	Code, UpdateTime string
	Now              weatherNow
	Daily            []weatherDaily
}

func (l *WeatherWidgetLogic) WeatherWidget(req *types.WeatherWidgetReq) (*types.WeatherWidgetRes, error) {
	if l.settings == nil || l.settings.APIKey == "" {
		return nil, ErrWeatherUnavailable
	}
	location := strings.TrimSpace(req.Location)
	if location == "" {
		location = strings.TrimSpace(l.settings.Location)
	}
	if location == "" {
		return nil, ErrWeatherLocation
	}
	host, err := url.Parse(l.settings.APIHost)
	if err != nil || host.Scheme != "https" || host.Hostname() == "" || host.User != nil || host.RawQuery != "" || host.Fragment != "" || (host.Path != "" && host.Path != "/") {
		return nil, ErrWeatherUnavailable
	}
	var now, daily weatherResponse
	var nowErr, dailyErr error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); nowErr = l.fetch(host, "now", location, &now) }()
	go func() { defer wg.Done(); dailyErr = l.fetch(host, "7d", location, &daily) }()
	wg.Wait()
	if nowErr != nil || dailyErr != nil || len(daily.Daily) != 7 || now.Now.ObsTime == "" {
		return nil, ErrWeatherUnavailable
	}

	result := &types.WeatherWidgetRes{
		Location: location, UpdatedAt: now.Now.ObsTime, Temperature: now.Now.Temp + "°",
		FeelsLike: now.Now.FeelsLike + "°", Condition: now.Now.Text, IconCode: now.Now.Icon,
		Details: fmt.Sprintf("体感 %s°\n%s %s级\n湿度 %s%% · 降水 %s mm\n气压 %s hPa · 能见度 %s km\n紫外线 %s",
			now.Now.FeelsLike, now.Now.WindDir, now.Now.WindScale, now.Now.Humidity, now.Now.Precip, now.Now.Pressure, now.Now.Vis, daily.Daily[0].UVIndex),
	}
	result.Icon, err = render.WeatherIcon(now.Now.Icon)
	if err != nil {
		return nil, err
	}
	result.SunriseIcon, err = render.SunIcon(true)
	if err != nil {
		return nil, err
	}
	result.SunsetIcon, err = render.SunIcon(false)
	if err != nil {
		return nil, err
	}
	for _, day := range daily.Daily {
		date, err := time.Parse(time.DateOnly, day.FxDate)
		if err != nil {
			return nil, ErrWeatherUnavailable
		}
		icon, err := render.WeatherIcon(day.IconDay)
		if err != nil {
			return nil, err
		}
		result.Forecast = append(result.Forecast, types.WeatherDay{
			Date: day.FxDate, Weekday: []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}[date.Weekday()],
			Text: day.TextDay, IconCode: day.IconDay, Icon: icon,
			MinTemp: day.TempMin + "°", MaxTemp: day.TempMax + "°",
			Sunrise: day.Sunrise, Sunset: day.Sunset,
			Detail: fmt.Sprintf("%s  %s°/%s°\n夜间 %s · %s %s级\n湿度 %s%% · 降水 %s mm", day.TextDay, day.TempMin, day.TempMax, day.TextNight, day.WindDirDay, day.WindScaleDay, day.Humidity, day.Precip),
		})
	}
	result.Today = result.Forecast[0]
	result.Range = "最低 " + result.Today.MinTemp + " / 最高 " + result.Today.MaxTemp
	result.Summary = fmt.Sprintf("体感 %s° · %s %s级\n湿度 %s%% · 紫外线 %s", now.Now.FeelsLike, now.Now.WindDir, now.Now.WindScale, now.Now.Humidity, daily.Daily[0].UVIndex)
	result.TemperatureImage, err = render.WeatherTemperature(result.Temperature)
	if err != nil {
		return nil, err
	}
	first, _ := time.Parse(time.DateOnly, result.Forecast[0].Date)
	last, _ := time.Parse(time.DateOnly, result.Forecast[6].Date)
	result.DateRange = first.Format("01.02") + "–" + last.Format("01.02")
	days := []*string{&result.Day1, &result.Day2, &result.Day3, &result.Day4, &result.Day5, &result.Day6, &result.Day7}
	columns := []*string{&result.Column1, &result.Column2, &result.Column3, &result.Column4, &result.Column5, &result.Column6, &result.Column7}
	calendarDays := []*string{&result.CalendarDay1, &result.CalendarDay2, &result.CalendarDay3, &result.CalendarDay4, &result.CalendarDay5, &result.CalendarDay6, &result.CalendarDay7}
	calendarHighDays := []*string{&result.CalendarHighDay1, &result.CalendarHighDay2, &result.CalendarHighDay3, &result.CalendarHighDay4, &result.CalendarHighDay5, &result.CalendarHighDay6, &result.CalendarHighDay7}
	heatmapDays := []*string{&result.HeatmapDay1, &result.HeatmapDay2, &result.HeatmapDay3, &result.HeatmapDay4, &result.HeatmapDay5, &result.HeatmapDay6, &result.HeatmapDay7}
	var points [7]render.ForecastPoint
	for i, day := range daily.Daily {
		high, highErr := strconv.Atoi(day.TempMax)
		low, lowErr := strconv.Atoi(day.TempMin)
		if highErr != nil || lowErr != nil {
			return nil, ErrWeatherUnavailable
		}
		points[i] = render.ForecastPoint{Icon: result.Forecast[i].Icon, High: high, Low: low}
		*days[i] = result.Forecast[i].Weekday
		if i == 0 {
			*days[i] = "今天"
		}
		*columns[i] = fmt.Sprintf("%s\n↑%d°\n\n\n\n\n↓%d°", *days[i], high, low)
		*calendarDays[i] = fmt.Sprintf("%s\n\n\n%d°\n%d°", *days[i], high, low)
		*calendarHighDays[i] = fmt.Sprintf("%s\n\n\n%d°", *days[i], high)
		*heatmapDays[i] = formatHeatmapDay(*days[i], day.TextDay, high, low)
		if i > 0 && result.Trend == "" {
			previous := points[i-1].High
			if high <= previous-3 {
				result.Trend = *days[i] + "降温 · " + day.TextDay
			} else if strings.Contains(day.TextDay, "雨") {
				result.Trend = *days[i] + " · " + day.TextDay
			}
		}
	}
	charts, err := render.WeatherChart(points)
	if err != nil {
		return nil, err
	}
	result.Chart1, result.Chart2, result.Chart3, result.Chart4 = charts[0], charts[1], charts[2], charts[3]
	trendCharts, err := render.WeatherTrendChart(points)
	if err != nil {
		return nil, err
	}
	result.TrendChart1, result.TrendChart2, result.TrendChart3, result.TrendChart4 = trendCharts[0], trendCharts[1], trendCharts[2], trendCharts[3]
	wideCharts, err := render.WeatherWideChart(points)
	if err != nil {
		return nil, err
	}
	result.WideChart1, result.WideChart2, result.WideChart3, result.WideChart4 = wideCharts[0], wideCharts[1], wideCharts[2], wideCharts[3]
	calendarIcons, err := render.WeatherCalendarIcons(points)
	if err != nil {
		return nil, err
	}
	result.CalendarIcon1, result.CalendarIcon2, result.CalendarIcon3, result.CalendarIcon4 = calendarIcons[0], calendarIcons[1], calendarIcons[2], calendarIcons[3]
	calendarLowIcons, err := render.WeatherCalendarLowIcons(points)
	if err != nil {
		return nil, err
	}
	result.CalendarLowIcon1, result.CalendarLowIcon2, result.CalendarLowIcon3, result.CalendarLowIcon4 = calendarLowIcons[0], calendarLowIcons[1], calendarLowIcons[2], calendarLowIcons[3]
	calendarTiles, err := render.WeatherCalendarTiles(points)
	if err != nil {
		return nil, err
	}
	result.CalendarTile1, result.CalendarTile2, result.CalendarTile3, result.CalendarTile4 = calendarTiles[0], calendarTiles[1], calendarTiles[2], calendarTiles[3]
	heatmapTiles, err := render.WeatherHeatmapTiles(points)
	if err != nil {
		return nil, err
	}
	result.HeatmapTile1, result.HeatmapTile2, result.HeatmapTile3, result.HeatmapTile4 = heatmapTiles[0], heatmapTiles[1], heatmapTiles[2], heatmapTiles[3]
	lowest := 0
	for i := 1; i < len(points); i++ {
		if points[i].Low < points[lowest].Low {
			lowest = i
		}
	}
	result.CalendarSummary = fmt.Sprintf("%s最低 %d°", *days[lowest], points[lowest].Low)
	if result.Trend != "" {
		result.CalendarSummary = result.Trend + " · " + result.CalendarSummary
	}
	result.SunTimes = fmt.Sprintf("日出 %s  日落 %s", result.Today.Sunrise, result.Today.Sunset)
	result.CompactRange = fmt.Sprintf("↑ %s   ↓ %s", result.Today.MaxTemp, result.Today.MinTemp)
	result.WeatherMetrics = fmt.Sprintf("%s %s级\n%s%%", now.Now.WindDir, now.Now.WindScale, now.Now.Humidity)
	result.SunMetrics = result.Today.Sunrise + "\n" + result.Today.Sunset
	result.MetricIcons, err = render.WeatherSmallIcons("wind", "raindrop")
	if err != nil {
		return nil, err
	}
	result.SunIcons, err = render.WeatherSmallIcons("sunrise", "sunset")
	if err != nil {
		return nil, err
	}
	result.Wind = fmt.Sprintf("%s %s级", now.Now.WindDir, now.Now.WindScale)
	result.Humidity = now.Now.Humidity + "%"
	result.CardIcon, err = render.WeatherFitIcon(result.Icon, 100)
	if err != nil {
		return nil, err
	}
	result.WindIcon, err = render.WeatherNamedIcon("wind", 32)
	if err != nil {
		return nil, err
	}
	result.HumidityIcon, err = render.WeatherNamedIcon("raindrop-line", 32)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (l *WeatherWidgetLogic) fetch(host *url.URL, path, location string, result *weatherResponse) error {
	endpoint := host.JoinPath("v7", "weather", path)
	endpoint.RawQuery = url.Values{"location": {location}, "lang": {"zh"}, "unit": {"m"}}.Encode()
	req, err := http.NewRequestWithContext(l.ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-QW-Api-Key", l.settings.APIKey)
	req.Header.Set("Accept", "application/json")
	response, err := weatherHTTP.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return ErrWeatherUnavailable
	}
	if err := json.NewDecoder(response.Body).Decode(result); err != nil {
		return err
	}
	if result.Code != "200" {
		return ErrWeatherUnavailable
	}
	return nil
}

// compactWeatherCondition keeps long forecast descriptions readable in a two-character column.
func compactWeatherCondition(condition string) string {
	if len([]rune(condition)) <= 2 {
		return condition
	}
	for _, match := range []struct{ contains, label string }{
		{"雨夹雪", "雨雪"}, {"雷阵雨", "雷雨"}, {"雷雨", "雷雨"},
		{"阵雨", "阵雨"}, {"暴雨", "暴雨"}, {"大雨", "大雨"},
		{"中雨", "中雨"}, {"小雨", "小雨"}, {"暴雪", "暴雪"},
		{"大雪", "大雪"}, {"中雪", "中雪"}, {"小雪", "小雪"},
		{"阵雪", "阵雪"}, {"多云", "多云"}, {"沙尘", "沙尘"},
		{"浮尘", "浮尘"}, {"雾", "雾"}, {"霾", "霾"},
		{"雨", "有雨"}, {"雪", "有雪"},
	} {
		if strings.Contains(condition, match.contains) {
			return match.label
		}
	}
	return string([]rune(condition)[:2])
}

func formatHeatmapDay(day, condition string, high, low int) string {
	center := func(label string) string {
		width := 0
		for _, char := range label {
			switch {
			case char >= '0' && char <= '9':
				width += 11
			case char == '°' || char == '-':
				width += 7
			default:
				width += 20
			}
		}
		return strings.Repeat(" ", max(0, (40-width)/10)) + label
	}
	return fmt.Sprintf("%s\n%s\n%s\n\n\n\n\n%s",
		day, center(compactWeatherCondition(condition)), center(fmt.Sprintf("%d°", high)), center(fmt.Sprintf("%d°", low)))
}
