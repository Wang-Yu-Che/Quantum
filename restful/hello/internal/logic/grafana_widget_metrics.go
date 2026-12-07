package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"Quantum/restful/hello/internal/config"
)

type grafanaMetrics struct {
	endpoint *url.URL
	user     string
	token    string
}

var grafanaHTTP = &http.Client{
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func grafanaSnapshot(ctx context.Context, settings config.GrafanaConfig, cockpit *config.CockpitConfig) (serverSnapshot, error) {
	var snapshot serverSnapshot
	base, err := url.Parse(settings.QueryURL)
	if err != nil || base.Scheme != "https" || base.Hostname() == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return snapshot, fmt.Errorf("invalid Grafana Cloud query endpoint")
	}
	metrics := grafanaMetrics{base, settings.User, settings.Token}
	instance, job := settings.Instance, settings.Job
	if metrics.user == "" || metrics.token == "" || instance == "" || job == "" {
		return snapshot, fmt.Errorf("Grafana Cloud query settings are incomplete")
	}

	host := fmt.Sprintf("instance=%s,job=%s", strconv.Quote(instance), strconv.Quote(job))
	disk := host + `,mountpoint="/",fstype!="rootfs"`
	cpuExpr := `100 * (1 - avg(rate(node_cpu_seconds_total{` + host + `,mode="idle"}[5m])))`
	memoryExpr := `clamp_min(100 * (1 - node_memory_MemAvailable_bytes{` + host + `} / node_memory_MemTotal_bytes{` + host + `}), 0)`
	diskExpr := `100 * (1 - node_filesystem_avail_bytes{` + disk + `} / node_filesystem_size_bytes{` + disk + `})`

	at := time.Now().UTC().Truncate(time.Second)
	snapshot.At = at
	ctx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()

	queries := []struct {
		name, expression string
		value            *float64
	}{
		{"CPU", cpuExpr, &snapshot.CPU},
		{"memory", memoryExpr, &snapshot.Memory},
		{"disk", diskExpr, &snapshot.Disk},
	}
	var wg sync.WaitGroup
	failures := make([]error, len(queries))
	for i, query := range queries {
		wg.Add(1)
		go func() {
			defer wg.Done()
			values, err := metrics.query(ctx, query.expression, at, i == 0 && cockpit == nil)
			if err != nil {
				failures[i] = fmt.Errorf("Grafana %s: %w", query.name, err)
				return
			}
			*query.value = values[len(values)-1]
			if i == 0 {
				snapshot.History = values
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		containers, err := metrics.podman(ctx, instance, at, cockpit != nil)
		if err != nil {
			logx.WithContext(ctx).Errorf("widget Podman query: %v", err)
			return
		}
		snapshot.Containers = containers
	}()
	if cockpit != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			snapshot.Host = metrics.hostTelemetry(ctx, host, cockpit.NetworkDevice, at)
		}()
	}
	wg.Wait()
	for _, failure := range failures {
		if failure != nil {
			return snapshot, failure
		}
	}
	return snapshot, nil
}

func (m grafanaMetrics) query(ctx context.Context, expr string, at time.Time, history bool) ([]float64, error) {
	queryPath, resultType := "query", "vector"
	params := url.Values{"query": {expr}}
	if history {
		queryPath, resultType = "query_range", "matrix"
		params.Set("start", strconv.FormatInt(at.Add(-29*time.Minute).Unix(), 10))
		params.Set("end", strconv.FormatInt(at.Unix(), 10))
		params.Set("step", "60")
	} else {
		params.Set("time", strconv.FormatInt(at.Unix(), 10))
	}
	rows, err := m.series(ctx, queryPath, resultType, params)
	if err != nil {
		return nil, err
	}
	if len(rows) != 1 {
		return nil, fmt.Errorf("expected one matching metric series")
	}
	result := rows[0]
	samples := result.Values
	if !history {
		samples = [][]json.RawMessage{result.Value}
	}
	// Read only the contiguous tail of the range so gaps aren't drawn as adjacent samples.
	values := make([]float64, 0, len(samples))
	expected := at.Unix()
	for i := len(samples) - 1; i >= 0; i-- {
		sample := samples[i]
		var timestamp float64
		var raw string
		if len(sample) != 2 || json.Unmarshal(sample[0], &timestamp) != nil ||
			timestamp != float64(expected) || json.Unmarshal(sample[1], &raw) != nil {
			break
		}
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			break
		}
		values = append(values, max(0, min(100, value)))
		expected -= 60
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("no current value in the metric series")
	}
	for i, j := 0, len(values)-1; i < j; i, j = i+1, j-1 {
		values[i], values[j] = values[j], values[i]
	}
	return values, nil
}

type grafanaSeries struct {
	Metric map[string]string
	Value  []json.RawMessage
	Values [][]json.RawMessage
}

func (m grafanaMetrics) series(ctx context.Context, queryPath, resultType string, params url.Values) ([]grafanaSeries, error) {
	endpoint := m.endpoint.JoinPath("api", "v1", queryPath)
	endpoint.RawQuery = params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("could not build query request")
	}
	req.SetBasicAuth(m.user, m.token)

	resp, err := grafanaHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("query returned HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Status string
		Data   struct {
			ResultType string
			Result     []grafanaSeries
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("invalid query response")
	}
	if payload.Status != "success" || payload.Data.ResultType != resultType {
		return nil, fmt.Errorf("unexpected Grafana query response")
	}
	return payload.Data.Result, nil
}
