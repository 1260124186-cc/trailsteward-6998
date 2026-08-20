# 修复前故障复现（Docker）

## 项目与标准命令

本项目是区域步道巡护协调服务，使用 Go 工具链运行。标准构建与测试命令为：

```bash
go build ./...
go test ./...
```

## 环境构建与编译

在记录目录的 Docker 构建上下文执行：

```bash
docker build -f .docker-bug/benzhi.Dockerfile -t go-trailsteward__012-bug:20260820 .docker-bug
```

该 Docker 构建已在本机完成，镜像内 `go build ./...` 通过；故障位于CORS OPTIONS 预检中间件。

## 故障触发步骤

在同一份埋错源码的 `env/` 目录内执行定向复现命令：

```bash
cd 2026-08-20/trailsteward__012/env
GOCACHE=/tmp/trailsteward-gocache go test -count=1 -run TestCorsDoesNotRunNextForOptionsRequests ./internal/httpapi
```

该命令已在 Docker 验证流程中连续执行并稳定复现基线故障。

## 实际错误输出

```text
options_middleware_test.go: OPTIONS request executed business handler
```

## 期望行为

OPTIONS 预检响应写出后不应继续执行后续业务处理器；正常 GET /healthz 仍应返回 200。
