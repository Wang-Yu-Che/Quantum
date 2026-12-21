// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"github.com/zeromicro/go-zero/rest"
	// "github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Weather *WeatherConfig `json:",optional"`
	Grafana *GrafanaConfig `json:",optional"`
	Cockpit CockpitConfig  `json:",optional"`
	// Hello zrpc.RpcClientConf
}

type GrafanaConfig struct {
	QueryURL string
	User     string
	Token    string
	Instance string
	Job      string
}

type CockpitConfig struct {
	NetworkDevice string  `json:",default=eth0"`
	CPUWarning    float64 `json:",default=85"`
	MemoryWarning float64 `json:",default=85"`
	DiskWarning   float64 `json:",default=85"`
	StaleSeconds  int     `json:",default=120"`
}

type WeatherConfig struct {
	APIHost  string
	APIKey   string
	Location string `json:",optional"`
}
