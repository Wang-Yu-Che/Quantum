// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"github.com/zeromicro/go-zero/rest"
	// "github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Grafana *GrafanaConfig `json:",optional"`
	// Hello zrpc.RpcClientConf
}

type GrafanaConfig struct {
	QueryURL string
	User     string
	Token    string
	Instance string
	Job      string
}
