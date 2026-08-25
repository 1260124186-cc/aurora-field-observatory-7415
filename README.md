# 极光野外信号观测服务

极光野外信号观测服务用于协调野外科研站点的极光信号接收、质量复核与观测窗口摘要。

## 运行
```bash
go run ./cmd/observatory
```
服务默认监听 `127.0.0.1:18087`。可通过 `OBSERVATORY_ADDR` 修改地址。

## 接口
- `GET /healthz`
- `GET, POST /stations`
- `GET /stations/{code}`
- `GET, POST /captures`
- `GET /reviews`
- `POST /reviews/{id}/claim`
- `POST /reviews/{id}/resolve`
- `GET /digests/{window}`

## 测试
```bash
go test ./...
```
