package logic

import (
	"context"
	"fmt"
	"time"

	"Quantum/restful/hello/internal/config"
	"Quantum/restful/hello/internal/render"
	"Quantum/restful/hello/internal/svc"
	"Quantum/restful/hello/internal/types"
)

type serverSnapshot struct {
	At         time.Time
	CPU        float64
	Memory     float64
	Disk       float64
	History    []float64
	Containers []podmanContainer
 Host hostTelemetry
}

type ServerWidgetLogic struct {
	ctx     context.Context
	grafana *config.GrafanaConfig
}

func NewServerWidgetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ServerWidgetLogic {
	return &ServerWidgetLogic{ctx: ctx, grafana: svcCtx.Config.Grafana}
}

func (l *ServerWidgetLogic) ServerWidget() (*types.ServerWidgetRes, error) {
	if l.grafana == nil {
		return nil, fmt.Errorf("Grafana Cloud query settings are missing")
	}
	snapshot, err := grafanaSnapshot(l.ctx, *l.grafana, nil)
	if err != nil {
		return nil, err
	}
	return renderCockpit(snapshot)
}

func renderCockpit(snapshot serverSnapshot) (*types.ServerWidgetRes, error) {
	response := &types.ServerWidgetRes{
		Health:           "SYSTEM NOMINAL",
		Sample:           "UPDATED " + snapshot.At.UTC().Format("15:04 UTC"),
		Containers:       []types.ServerContainer{},
		ContainerSummary: "PODMAN DATA UNAVAILABLE",
	}
	if max(snapshot.CPU, snapshot.Memory, snapshot.Disk) >= 85 {
		response.Health = "HIGH LOAD"
	}
	for _, metric := range []struct {
		label string
		value float64
		image *[]byte
	}{
		{"CPU", snapshot.CPU, &response.CPU},
		{"RAM", snapshot.Memory, &response.Memory},
		{"DISK", snapshot.Disk, &response.Disk},
	} {
		var err error
		*metric.image, err = render.Ring(metric.label, metric.value)
		if err != nil {
			return nil, err
		}
	}
	var err error
	response.History, err = render.Sparkline(snapshot.History)
	if err != nil {
		return nil, err
	}

	if len(snapshot.Containers) == 0 {
		return response, nil
	}
	stopped := 0
	for _, container := range snapshot.Containers {
		if container.Status == "STOPPED" {
			stopped++
		}
	}
	response.ContainerSummary = fmt.Sprintf("%d STOPPED / %d TOTAL", stopped, len(snapshot.Containers))
	slots := []struct {
		name, status *string
		image        *[]byte
	}{
		{&response.Name1, &response.Status1, &response.Container1},
		{&response.Name2, &response.Status2, &response.Container2},
		{&response.Name3, &response.Status3, &response.Container3},
	}
	if extra := len(snapshot.Containers) - len(slots); extra > 0 {
		response.ContainerSummary += fmt.Sprintf("  +%d MORE", extra)
	}
	for i, container := range snapshot.Containers[:min(len(slots), len(snapshot.Containers))] {
		image, err := render.Container(container.Status, container.CPU, container.Memory)
		if err != nil {
			return nil, err
		}
		name := []rune(container.Name)
		if len(name) > 12 {
			name = append(name[:11], '…')
		}
		card := types.ServerContainer{Name: string(name), Status: container.Status, Image: image}
		response.Containers = append(response.Containers, card)
		*slots[i].name, *slots[i].status, *slots[i].image = card.Name, card.Status, card.Image
	}
	return response, nil
}
