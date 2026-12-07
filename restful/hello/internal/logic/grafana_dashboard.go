package logic

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"strconv"
	"time"
)

type hostTelemetry struct {
	Up, Timestamp, Cores, RAM, Upload, Download *float64
}

func (m grafanaMetrics) hostTelemetry(ctx context.Context, host, device string, at time.Time) hostTelemetry {
	var result hostTelemetry
	if device == "" {
		device = "eth0"
	}
	selector := "{" + host + "}"
	network := "{" + host + ",device=" + strconv.Quote(device) + "}"
	queries := []struct {
		label, expression string
		value             **float64
	}{
		{"up", "up" + selector, &result.Up},
		{"timestamp", "timestamp(up" + selector + ")", &result.Timestamp},
		{"cores", "count(node_cpu_seconds_total{" + host + `,mode="idle"})`, &result.Cores},
		{"ram", "node_memory_MemTotal_bytes" + selector, &result.RAM},
		{"upload", "rate(node_network_transmit_bytes_total" + network + "[1m])", &result.Upload},
		{"download", "rate(node_network_receive_bytes_total" + network + "[1m])", &result.Download},
	}
	fields := make(map[string]**float64, len(queries))
	expr := ""
	for _, query := range queries {
		if expr != "" {
			expr += " or "
		}
		expr += `label_replace(` + query.expression + `, "field", "` + query.label + `", "", ".*")`
		fields[query.label] = query.value
	}
	rows, err := m.series(ctx, "query", "vector", url.Values{
		"query": {expr}, "time": {strconv.FormatInt(at.Unix(), 10)},
	})
	if err != nil {
		return result
	}
	for _, row := range rows {
		field := fields[row.Metric["field"]]
		if len(row.Value) != 2 || field == nil {
			continue
		}
		var raw string
		if json.Unmarshal(row.Value[1], &raw) != nil {
			continue
		}
		value, err := strconv.ParseFloat(raw, 64)
		if err == nil && !math.IsNaN(value) && !math.IsInf(value, 0) {
			*field = &value
		}
	}
	return result
}
