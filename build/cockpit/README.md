# 服务器驾驶舱

`GET /api/widget/server` 返回一份供 Card 和 Expanded 共用的 JSON。现有 `GET /api/widget` 继续提供时间进度数据。

| 字段 | 内容 |
| --- | --- |
| `health`、`sample` | 宿主机负载状态和 UTC 更新时间。CPU、内存或磁盘任一达到 85% 时显示高负载 |
| `cpu`、`memory`、`disk`、`history` | CPU、内存、磁盘环形仪表和最近最多 30 个分钟采样的 CPU 波形 |
| `containers` | 目前返回空数组，布局仍保留容器展示字段 |
| `containerSummary` | 目前显示 `PODMAN DATA UNAVAILABLE` |

所有图片字段都直接返回 Base64 编码的 100 × 100 灰度 PNG。Grafana 配置缺失或指标查询失败时返回 HTTP 503，Even 可保留上一次成功的数据。

## 复用宿主机 Alloy 和 Grafana Cloud

现有 Alloy 按原配置上报。Quantum Pod 只发出 HTTPS 指标查询，沿用 [Node Exporter Full 1860](https://grafana.com/grafana/dashboards/1860-node-exporter-full/) 的 CPU Busy、RAM Used 和 Root FS Used 口径。CPU 使用 5 分钟速率窗口，波形取最近 30 个一分钟查询点。

生产模板 `restful/hello/etc/hello-prod.yaml` 已配置 Query Endpoint、Metrics Instance ID 和 ECS 标签。把具有 `metrics:read` 权限的令牌存入 GitHub 仓库的 Actions Secret `GRAFANA_READ_TOKEN`。CD 会生成宿主机私有的 `/etc/quantum/hello-prod.yaml`，通过 Quadlet 只读挂载到容器里的 `/app/etc/hello-prod.yaml`。镜像内的模板保留空令牌。

如果未设置 Secret，CD 跳过生成步骤。宿主机已有私有配置时继续复用，否则容器使用镜像内的模板。Grafana 查询模式无需挂载宿主机采样目录。Expanded 显示 `PODMAN DATA UNAVAILABLE`。可用 [Grafana Cloud 查询文档](https://grafana.com/docs/grafana-cloud/send-data/metrics/metrics-prometheus/query-http-api/) 核对查询端点和凭据。

用 `curl --fail http://127.0.0.1:8888/api/widget/server` 检查部署结果。手机侧通过私网 HTTPS 访问接口。
