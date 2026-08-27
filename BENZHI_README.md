基于 Go 实现的 OilSeed 项目，一款油籽浸出、脱溶、蒸发与精炼联控服务，负责生产批次状态、设备联锁、质量证据和本地恢复。

## 构建

项目依赖已经保存在 vendor 目录，可在项目根目录离线构建。

```text
go build -mod=vendor ./...
```

## 运行

服务默认监听 `127.0.0.1:21259`，数据写入 `./data`。

```text
go run -mod=vendor ./cmd/oilseed
```

健康检查为 `GET /healthz`。控制面提供生产批次、流路、溶剂状态、质量样本和事件查询 API。
