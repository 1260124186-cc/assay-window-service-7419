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
--- FAIL: TestWindowKeepsValueNormalizedAtIngestionTime (0.00s)
    profile_history_test.go:36: average = 8, want normalized value saved at ingestion
FAIL
```

## 期望行为

更新通道参考配置后，已采集读数的历史窗口统计应保持采集时的结果。
