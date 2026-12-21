package logic

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"Quantum/restful/hello/internal/config"
	"Quantum/restful/hello/internal/types"
)

func TestWeatherWidget(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-QW-Api-Key") != "test" || r.URL.Query().Get("location") != "101010100" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/v7/weather/now":
			json.NewEncoder(w).Encode(map[string]any{"code": "200", "now": map[string]string{
				"obsTime": "2026-12-21T10:00+08:00", "temp": "12", "feelsLike": "10", "icon": "100",
				"text": "晴", "windDir": "北风", "windScale": "2", "humidity": "40", "precip": "0",
				"pressure": "1020", "vis": "10",
			}})
		case "/v7/weather/7d":
			days := make([]map[string]string, 7)
			for i := range days {
				days[i] = map[string]string{
					"fxDate":  time.Date(2026, 12, 21+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly),
					"sunrise": "07:20", "sunset": "16:50", "tempMax": "15", "tempMin": "2",
					"iconDay": "100", "textDay": "晴", "textNight": "晴", "uvIndex": "3",
				}
			}
			json.NewEncoder(w).Encode(map[string]any{"code": "200", "daily": days})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	previous := weatherHTTP
	weatherHTTP = server.Client()
	defer func() { weatherHTTP = previous }()

	logic := WeatherWidgetLogic{ctx: context.Background(), settings: &config.WeatherConfig{
		APIHost: server.URL, APIKey: "test", Location: "101010100",
	}}
	response, err := logic.WeatherWidget(&types.WeatherWidgetReq{})
	if err != nil {
		t.Fatal(err)
	}
	if response.Temperature != "12°" || response.Condition != "晴" || response.SunTimes != "日出 07:20  日落 16:50" || len(response.Forecast) != 7 {
		t.Fatal("unexpected weather response")
	}
	for _, image := range [][]byte{response.Icon, response.SunriseIcon, response.SunsetIcon, response.Forecast[6].Icon} {
		decoded, err := png.DecodeConfig(bytes.NewReader(image))
		if err != nil || decoded.Width != 96 || decoded.Height != 96 {
			t.Fatalf("invalid Meteocons image: %v", err)
		}
	}
	for _, image := range [][]byte{response.MetricIcons, response.SunIcons} {
		decoded, err := png.DecodeConfig(bytes.NewReader(image))
		if err != nil || decoded.Width != 24 || decoded.Height != 56 {
			t.Fatalf("invalid compact icon strip: %v", err)
		}
	}
	logic.settings.APIKey = "wrong"
	if _, err := logic.WeatherWidget(&types.WeatherWidgetReq{}); err != ErrWeatherUnavailable {
		t.Fatalf("upstream failure: %v", err)
	}
	logic.settings.APIKey = "test"
	logic.settings.Location = ""
	if _, err := logic.WeatherWidget(&types.WeatherWidgetReq{}); err != ErrWeatherLocation {
		t.Fatalf("missing location: %v", err)
	}
}
