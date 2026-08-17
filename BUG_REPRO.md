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
--- FAIL: TestConcurrentDuplicateSubmissionsPersistOnlyOneReading (0.02s)
    duplicate_test.go:54: successes = 24, duplicates = 0
FAIL
```

## 期望行为

同一个读数被同时重试上报时，只应保留一条记录，其余请求应被识别为重复。
