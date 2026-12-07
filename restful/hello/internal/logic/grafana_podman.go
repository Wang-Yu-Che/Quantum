package logic

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"sort"
	"strconv"
	"time"
)

type podmanContainer struct {
	Name        string
	Status      string
	CPU, Memory *float64
 Bytes *float64
}

func (m grafanaMetrics) podman(ctx context.Context, instance string, at time.Time, dashboard bool) ([]podmanContainer, error) {
	target := `{instance=` + strconv.Quote(instance) + `,job="integrations/podman"}`
	expr := `podman_container_info` + target + ` or podman_container_state` + target +
		` or label_replace(100 * rate(podman_container_cpu_seconds_total` + target + `[2m]), "usage", "cpu", "", ".*")` +
		` or label_replace(100 * (podman_container_mem_usage_bytes` + target + ` / podman_container_mem_limit_bytes` + target + `), "usage", "memory", "", ".*")`
	if dashboard {
		expr += ` or label_replace(podman_container_mem_usage_bytes` + target + `, "usage", "bytes", "", ".*")` +
			` or label_replace(count_over_time((podman_container_state` + target + ` == 5)[2m:15s]), "usage", "restarted", "", ".*")`
	}
	rows, err := m.series(ctx, "query", "vector", url.Values{
		"query": {expr}, "time": {strconv.FormatInt(at.Unix(), 10)},
	})
	if err != nil || len(rows) == 0 {
		return nil, err
	}

	names := map[string]string{}
	states := map[string]string{}
	cpu, memory := map[string]*float64{}, map[string]*float64{}
	bytes, restarted := map[string]*float64{}, map[string]bool{}
	for _, row := range rows {
		id := row.Metric["id"]
		if len(row.Value) != 2 || id == "" {
			continue
		}
		var raw string
		if json.Unmarshal(row.Value[1], &raw) != nil {
			continue
		}
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		switch row.Metric["__name__"] {
		case "podman_container_info":
			names[id] = row.Metric["name"]
		case "podman_container_state":
			switch int(value) {
			case 2:
				states[id] = "RUNNING"
			case 3, 5:
				states[id] = "STOPPED"
			case 4:
				states[id] = "PAUSED"
			}
		default:
			switch row.Metric["usage"] {
			case "cpu":
				cpu[id] = &value
			case "memory":
				memory[id] = &value
			case "bytes":
				bytes[id] = &value
			case "restarted":
				restarted[id] = value > 0
			}
		}
	}
	if len(names) == 0 {
		return nil, nil
	}
	containers := make([]podmanContainer, 0, len(names))
	for id, name := range names {
		status := states[id]
		if status == "" {
			status = "UNKNOWN"
		}
		if status == "RUNNING" && restarted[id] {
			status = "RESTARTING"
		}
		containers = append(containers, podmanContainer{name, status, cpu[id], memory[id], bytes[id]})
	}
	sort.Slice(containers, func(i, j int) bool {
		left, right := containers[i], containers[j]
		leftStopped, rightStopped := left.Status == "STOPPED", right.Status == "STOPPED"
		if leftStopped != rightStopped {
			return leftStopped
		}
		if load(left) != load(right) {
			return load(left) > load(right)
		}
		return left.Name < right.Name
	})
	return containers, nil
}

func load(container podmanContainer) float64 {
	var cpu, memory float64
	if container.CPU != nil {
		cpu = *container.CPU
	}
	if container.Memory != nil {
		memory = *container.Memory
	}
	return max(cpu, memory)
}
