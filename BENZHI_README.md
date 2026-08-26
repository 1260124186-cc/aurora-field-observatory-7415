# aurora-field-observatory__007 Docker 交付说明

基于 Go 实现的科研观测后端 Web 服务，一款后端服务，处理野外观测站登记、极光信号批次接收、质量复核和窗口摘要导出。

## 项目概览
- 极光野外信号观测服务用于协调野外科研站点的极光信号接收、质量复核与观测窗口摘要。
- Go module: `example.com/aurora-field-observatory`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/observatory
```

## Docker 构建

```bash
./build_benzhi_docker.sh aurora-field-observatory__007-benzhi linux/amd64
docker run --rm -it aurora-field-observatory__007-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18087`
