# assay-window-service__003 Docker 交付说明

## 项目概览
- Assay Window Service is a small HTTP service for laboratory teams that collect
- Go module: `assay-window-service`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh assay-window-service__003-benzhi linux/amd64
docker run --rm -it assay-window-service__003-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `10`, `8080`
