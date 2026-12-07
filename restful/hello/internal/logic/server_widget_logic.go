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
	At      time.Time
	CPU     float64
	Memory  float64
	Disk    float64
	History []float64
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
	snapshot, err := grafanaSnapshot(l.ctx, *l.grafana)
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

	return response, nil
}
