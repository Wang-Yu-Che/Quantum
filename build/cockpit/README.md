# 服务器驾驶舱

`GET /api/widget/server` 返回一份供 Card 和 Expanded 共用的 JSON。现有 `GET /api/widget` 继续提供时间进度数据。

| 字段 | 内容 |
| --- | --- |
| `health`、`sample` | 宿主机负载状态和 UTC 更新时间。CPU、内存或磁盘任一达到 85% 时显示高负载 |
| `cpu`、`memory`、`disk`、`history` | CPU、内存、磁盘环形仪表和最近最多 30 个分钟采样的 CPU 波形 |
| `containers` | 最多三张容器卡片，已停止的容器优先，随后按 CPU 或内存负载排序 |
| `containerSummary` | 停止数量、总数及超出显示数量 |

所有图片字段都直接返回 Base64 编码的 100 × 100 灰度 PNG。Grafana 配置缺失或指标查询失败时返回 HTTP 503，Even 可保留上一次成功的数据。

## 复用宿主机 Alloy 和 Grafana Cloud

现有 Alloy 按原配置上报。Quantum Pod 只发出 HTTPS 指标查询，沿用 [Node Exporter Full 1860](https://grafana.com/grafana/dashboards/1860-node-exporter-full/) 的 CPU Busy、RAM Used 和 Root FS Used 口径。CPU 使用 5 分钟速率窗口，波形取最近 30 个一分钟查询点。

生产模板 `restful/hello/etc/hello-prod.yaml` 已配置 Query Endpoint、Metrics Instance ID 和 ECS 标签。把具有 `metrics:read` 权限的令牌存入 GitHub 仓库的 Actions Secret `GRAFANA_READ_TOKEN`。CD 会生成宿主机私有的 `/etc/quantum/hello-prod.yaml`，通过 Quadlet 只读挂载到容器里的 `/app/etc/hello-prod.yaml`。镜像内的模板保留空令牌。

如果未设置 Secret，CD 跳过生成步骤。宿主机已有私有配置时继续复用，否则容器使用镜像内的模板。Grafana 查询模式无需挂载宿主机采样目录。可用 [Grafana Cloud 查询文档](https://grafana.com/docs/grafana-cloud/send-data/metrics/metrics-prometheus/query-http-api/) 核对查询端点和凭据。

用 `curl --fail http://127.0.0.1:8888/api/widget/server` 检查部署结果。手机侧通过私网 HTTPS 访问接口。

## Podman 容器指标

在宿主机安装本目录的 `quantum-podman-exporter.service` 到 `/etc/systemd/system/` 并启用。服务复用本机 Podman socket，指标地址只监听 `127.0.0.1:9882`。将 `podman.alloy` 的配置并入现有 Alloy 配置，保持 `instance` 与 Quantum 的 `Grafana.Instance` 一致，先通过 `alloy validate`，再重载 Alloy。配置复用已有的 `prometheus.remote_write.metrics_service`。

Quantum 通过 `job="integrations/podman"` 查询容器清单、状态、CPU 和内存。CPU 百分比按单核计，内存按该容器内存上限计。容器指标暂不可用时 Expanded 显示 `PODMAN DATA UNAVAILABLE`，Card 仍可刷新宿主机指标。

## 融合三环 Widget

新版使用 `GET /api/widget/server/v2`，旧版 Widget 继续使用 `/api/widget/server`。新版返回可直接绑定的中文文字与 PNG。每个视图的图片尺寸由 EvenWidgets 的布局声明。

- 宿主机网络速率为 `Cockpit.NetworkDevice` 对应网卡最近一分钟的收发速率。生产网卡为 `eth0`。
- 容器 CPU 百分比为容器消耗的 CPU 时间速率除以宿主机逻辑 CPU 数，绘制范围为 0–100%。容器内环计算内存占用字节数除以宿主机物理内存，文字显示实际占用量。
- `Cockpit.CPUWarning`、`MemoryWarning`、`DiskWarning` 默认均为 85。默认超过 120 秒的宿主机可用性样本视为过期。新版在上游查询失败时仍返回状态 JSON，以便手机清除已过期的数据。
- 只有采样发现同一容器 ID 在最近两分钟内退出并恢复运行，才在刷新时显示重启图标。采样间隔内完成的重启和换 ID 的重建可能跳过该状态。
- 新版复用现有 Alloy 和 Podman 指标。Expanded 优先显示已停止的容器，最多三项，超出数量在标题区标出。
