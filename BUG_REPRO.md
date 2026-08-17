# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26，服务入口为 `go run ./cmd/server`。容器内标准检查命令为：

```bash
go build ./...
go test ./...
```

## 环境构建与编译

在 `linux/arm64` 上执行构建并在容器内运行标准检查。修复前代码可编译，故障在业务检查阶段触发。

## 故障触发步骤

在容器内执行：

```bash
go test ./...
```

## 实际错误输出

```text
--- FAIL: TestInvalidProfileDoesNotBlockLaterProfileUpdate (0.10s)
    profile_lock_test.go:34: valid profile update remained blocked after invalid input
FAIL
```

## 期望行为

一次无效配置请求返回后，后续合法配置应立即可以提交，不应持续阻塞。
