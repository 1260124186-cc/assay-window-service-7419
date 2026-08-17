# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26，服务入口为 `go run ./cmd/server`。容器内标准检查命令为：

```bash
go build ./...
go test ./...
```

## 环境构建与编译

在 `linux/arm64` 上构建镜像成功，容器内 `go build ./...` 成功。

## 故障触发步骤

在容器内执行：

```bash
go test ./...
```

## 实际错误输出

```text
--- FAIL: TestCanceledIngestDoesNotPersistReading (0.00s)
    context_test.go:28: error = <nil>, want context.Canceled
FAIL
```

## 期望行为

请求已经取消时，读数不应继续写入，调用方应收到取消错误。
