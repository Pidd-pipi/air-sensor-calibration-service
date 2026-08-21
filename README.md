# Air Sensor Calibration Service

空气传感器校准排程服务：管理传感器台账与校准记录（排程、状态流转、测量录入、复核关闭、统计与批量对账）。`backend` 是独立 Go 模块，根目录保存运行契约和交付文档。

## Quick Start

```bash
cp .env.example .env
cd backend
go test ./...
go run .
```

服务默认监听 `http://127.0.0.1:8080`，健康检查为 `GET /health`。

## API Surface

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/health` | service health |
| GET | `/api/sensors` | list sensors |
| POST | `/api/sensors/status` | update a sensor status |
| GET | `/api/calibrations` | list calibration records with query filters |
| POST | `/api/calibrations` | create a calibration record |
| GET | `/api/calibrations/{id}` | record detail |
| POST | `/api/calibrations/{id}/transition` | transition record status |
| POST | `/api/calibrations/{id}/complete` | record measurement and compute drift |
| GET | `/api/calibrations/{id}/audit` | record audit trail |
| GET | `/api/calibrations/stats` | calibration statistics |
| GET | `/api/calibrations/report` | calibration report |
| POST | `/api/calibrations/reconcile` | run batch reconcile |
| GET | `/api/calibrations/schedule` | scheduling suggestions |
| GET | `/` | embedded operator page |

状态更新请求示例：`{"id":"aq-22","status":"in_progress"}`。
创建校准记录示例：`{"sensor_id":"aq-22","subject":"月度校准","priority":"normal","site":"物流门岗","tolerance_ppm":5}`。
状态流转：`queued → active ↔ paused → reviewing → closed`；完成测量后记录进入 `reviewing`，复核通过后流转到 `closed` 并把漂移写回传感器。

错误响应使用稳定的 HTTP 状态码和 JSON 错误消息：不存在资源 404、修订冲突 409、非法请求 400。

## Environment

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `8080` | HTTP listen port |

## Repository Layout

```text
.
├── backend/              # Go module and application runtime
│   ├── web/              # embedded operator assets
│   ├── *.go              # domain, service, storage and HTTP layers
│   ├── go.mod
│   └── Dockerfile
├── database/             # persistence extension point
├── output/               # verification notes, no build artifacts
└── runtime_smoke.json    # executable startup contract
```

## Verification

Run `gofmt -w .`, `go test ./...`, `go build ./...`, then exercise health, list, create, transition, complete, stats, report, reconcile, schedule, and the static page. Stop the process after verification; build outputs must remain outside the repository.
