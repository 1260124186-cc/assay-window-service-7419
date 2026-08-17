# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26，服务入口为 `go run ./cmd/server`。容器内标准检查命令为：

```bash
go build ./...
go test ./...
```

## 环境构建与编译

在 `linux/arm64` 上执行：

```bash
docker build --progress=plain -f benzhi.Dockerfile -t go-assay-window-service__001-bug:20260817 .
```

镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤

在容器内执行：

```bash
go test ./...
```

## 实际错误输出

```text
--- FAIL: TestUnknownChannelReadingReturnsNotFound (0.00s)
    profile_error_test.go:26: status = 500, want 404: {"error":"load profile for missing: reference profile not found: missing"}
FAIL
```

## 期望行为

未配置参考值的通道提交读数时，调用方应得到 404，而不是服务内部错误。
