package logic

import (
	"context"
	"fmt"
	"math"
	"time"

	"Quantum/restful/hello/internal/config"
	"Quantum/restful/hello/internal/render"
	"Quantum/restful/hello/internal/svc"
	"Quantum/restful/hello/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DashboardWidgetLogic struct {
	ctx    context.Context
	config config.Config
}

func NewDashboardWidgetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DashboardWidgetLogic {
	return &DashboardWidgetLogic{ctx: ctx, config: svcCtx.Config}
}

func (l *DashboardWidgetLogic) DashboardWidget() (*types.DashboardWidgetRes, error) {
	if l.config.Grafana == nil {
		return dashboardResponse(serverSnapshot{}, l.config.Cockpit, false)
	}
	snapshot, err := grafanaSnapshot(l.ctx, *l.config.Grafana, &l.config.Cockpit)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("dashboard widget: %v", err)
	}
	return dashboardResponse(snapshot, l.config.Cockpit, err == nil)
}

func dashboardResponse(s serverSnapshot, cfg config.CockpitConfig, valid bool) (*types.DashboardWidgetRes, error) {
	response := &types.DashboardWidgetRes{
		Online: "! 更新异常", PodmanCount: "—/—", ExpandedCount: "容器数据不可用", Network: "↑ —    ↓ —",
	}
	values := [3]render.RingValue{{Percent: -1}, {Percent: -1}, {Percent: -1}}
	var states [3]string
	thresholds := [3]float64{cfg.CPUWarning, cfg.MemoryWarning, cfg.DiskWarning}
	for i, threshold := range thresholds {
		if threshold <= 0 {
			thresholds[i] = 85
		}
	}

	staleAfter := time.Duration(cfg.StaleSeconds) * time.Second
	if staleAfter <= 0 {
		staleAfter = 2 * time.Minute
	}
	fresh := s.Host.Timestamp != nil && s.At.Sub(time.Unix(int64(*s.Host.Timestamp), 0)) <= staleAfter
	if fresh && s.Host.Up != nil && *s.Host.Up == 0 {
		response.Online = "○ 离线"
	} else if valid && fresh && s.Host.Up != nil && *s.Host.Up == 1 {
		response.Online = "● 在线"
		for i, value := range []float64{s.CPU, s.Memory, s.Disk} {
			warning := value >= thresholds[i]
			values[i] = render.RingValue{Percent: percent(value), Warning: warning}
			if warning {
				response.Online = "! 告警"
			}
		}
		response.Online += "\n" + time.Unix(int64(*s.Host.Timestamp), 0).In(shanghai).Format("15:04")
		response.Network = "↑ " + displaySpeed(s.Host.Upload) + "    ↓ " + displaySpeed(s.Host.Download)
		if len(s.Containers) > 0 {
			running := 0
			for _, container := range s.Containers {
				if container.Status == "RUNNING" || container.Status == "RESTARTING" {
					running++
				}
			}
			response.PodmanCount = fmt.Sprintf("%d/%d", running, len(s.Containers))
			response.ExpandedCount = response.PodmanCount + " 运行中"
			if hidden := len(s.Containers) - 3; hidden > 0 {
				response.ExpandedCount += fmt.Sprintf("  +%d", hidden)
			}
		}
	} else {
		s.Containers = nil
	}
	if response.Online == "○ 离线" {
		s.Containers = nil
	}

	slots := []struct {
		name, detail *string
		image        *[]byte
	}{
		{&response.Name1, &response.Detail1, &response.Container1},
		{&response.Name2, &response.Detail2, &response.Container2},
		{&response.Name3, &response.Detail3, &response.Container3},
	}
	for i, slot := range slots {
		cpu, ram, status := -1, -1, ""
		if i < len(s.Containers) {
			container := s.Containers[i]
			status = container.Status
			states[i] = status
			name := []rune(container.Name)
			if len(name) > 14 {
				name = append(name[:13], '…')
			}
			*slot.name = string(name)
			cpuDisplay, memoryDisplay := "—", "—"
			if status == "RUNNING" || status == "RESTARTING" {
				if container.CPU != nil && s.Host.Cores != nil && *s.Host.Cores > 0 {
					cpu = percent(*container.CPU / *s.Host.Cores)
					cpuDisplay = fmt.Sprintf("%d%%", cpu)
				}
				if container.Bytes != nil {
					memoryDisplay = byteLabel(*container.Bytes)
					if s.Host.RAM != nil && *s.Host.RAM > 0 {
						ram = percent(100 * *container.Bytes / *s.Host.RAM)
					}
				}
			}
			stateLabel := map[string]string{"RUNNING": "运行中", "STOPPED": "! 已停止", "PAUSED": "已暂停", "RESTARTING": "重启中", "UNKNOWN": "状态未知"}[status]
			*slot.detail = fmt.Sprintf("CPU %s\n内存 %s\n%s", cpuDisplay, memoryDisplay, stateLabel)
		}
		var err error
		*slot.image, err = render.ContainerRings(render.RingValue{Percent: cpu, Warning: float64(cpu) >= thresholds[0]},
			render.RingValue{Percent: ram, Warning: float64(ram) >= thresholds[1]}, status)
		if err != nil {
			return nil, err
		}
	}
	images := []struct {
		target *[]byte
		draw   func() ([]byte, error)
	}{
		{&response.Rings, func() ([]byte, error) { return render.ActivityRings(values) }},
		{&response.LegendDots, func() ([]byte, error) { return render.LegendDots(values) }},
		{&response.Percentages, func() ([]byte, error) { return render.Percentages(values) }},
		{&response.PodmanIcons, func() ([]byte, error) { return render.StatusIcons(states) }},
	}
	for _, item := range images {
		png, err := item.draw()
		if err != nil {
			return nil, err
		}
		*item.target = png
	}
	return response, nil
}

func percent(value float64) int {
	return int(math.Round(max(0, min(100, value))))
}

func displaySpeed(value *float64) string {
	if value == nil {
		return "—"
	}
	if *value < 1000 {
		return fmt.Sprintf("%.0f B/s", *value)
	}
	if *value < 1_000_000 {
		return fmt.Sprintf("%.1f KB/s", *value/1000)
	}
	return fmt.Sprintf("%.1f MB/s", *value/1_000_000)
}

func byteLabel(value float64) string {
	if value >= 1<<30 {
		return fmt.Sprintf("%.1f GiB", value/(1<<30))
	}
	if value >= 1<<20 {
		return fmt.Sprintf("%.0f MiB", value/(1<<20))
	}
	return fmt.Sprintf("%.0f KiB", value/(1<<10))
}
