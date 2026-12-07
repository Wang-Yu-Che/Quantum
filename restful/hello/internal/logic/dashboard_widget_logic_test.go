package logic

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
	"time"

	"Quantum/restful/hello/internal/config"
)

func TestDashboardResponse(t *testing.T) {
	at := time.Date(2026, 12, 7, 5, 48, 0, 0, time.UTC)
	number := func(value float64) *float64 { return &value }
	snapshot := serverSnapshot{
		At: at, CPU: 80, Memory: 76, Disk: 42,
		Host: hostTelemetry{Up: number(1), Timestamp: number(float64(at.Unix())), Cores: number(2), RAM: number(2 << 30), Upload: number(12000), Download: number(48000)},
		Containers: []podmanContainer{{Name: "hello-api", Status: "RUNNING", CPU: number(24), Bytes: number(48 << 20)},
			{Name: "hello-rpc", Status: "RESTARTING", CPU: number(10), Bytes: number(32 << 20)}, {Name: "hermes", Status: "STOPPED"}, {Name: "extra", Status: "RUNNING"}},
	}
	cfg := config.CockpitConfig{CPUWarning: 75, StaleSeconds: 120}
	result, err := dashboardResponse(snapshot, cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	if result.Online != "! 告警\n13:48" || result.Network != "↑ 12.0 KB/s    ↓ 48.0 KB/s" || result.ExpandedCount != "3/4 运行中  +1" {
		t.Fatalf("unexpected dashboard labels: %q, %q, %q", result.Online, result.Network, result.ExpandedCount)
	}
	if !strings.Contains(result.Detail1, "CPU 12%\n内存 48 MiB") || !strings.Contains(result.Detail2, "重启中") || !strings.Contains(result.Detail3, "已停止") {
		t.Fatal("container metrics or status missing")
	}
	for _, image := range []struct {
		data []byte
		w, h int
	}{
		{result.Rings, 100, 100}, {result.LegendDots, 20, 100}, {result.Percentages, 92, 100}, {result.PodmanIcons, 92, 24},
		{result.Container1, 100, 100}, {result.Container2, 100, 100}, {result.Container3, 100, 100},
	} {
		decoded, err := png.Decode(bytes.NewReader(image.data))
		if err != nil {
			t.Fatal(err)
		}
		if decoded.Bounds().Dx() != image.w || decoded.Bounds().Dy() != image.h {
			t.Fatal("incorrect dimensions")
		}
		if _, _, _, alpha := decoded.At(0, 0).RGBA(); alpha != 0 {
			t.Fatal("background is not transparent")
		}
	}
	snapshot.Host.Up = number(0)
	offline, err := dashboardResponse(snapshot, cfg, false)
	if err != nil || offline.Online != "○ 离线" || offline.Name1 != "" || offline.Network != "↑ —    ↓ —" {
		t.Fatalf("offline response leaked metrics: %v", err)
	}
	snapshot.Host.Timestamp = number(float64(at.Add(-3 * time.Minute).Unix()))
	stale, err := dashboardResponse(snapshot, cfg, true)
	if err != nil || stale.Online != "! 更新异常" || stale.Name1 != "" || stale.Network != "↑ —    ↓ —" {
		t.Fatalf("stale response leaked metrics: %v", err)
	}
}
