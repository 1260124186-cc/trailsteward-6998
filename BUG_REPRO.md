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
docker build -f .docker-bug/benzhi.Dockerfile -t go-trailsteward__011-bug:20260820 .docker-bug
```

该 Docker 构建已在本机完成，镜像内 `go build ./...` 通过；故障位于安全提示精确过期边界的摘要可见性。

## 故障触发步骤

在同一份埋错源码的 `env/` 目录内执行定向复现命令：

```bash
cd 2026-08-20/trailsteward__011/env
GOCACHE=/tmp/trailsteward-gocache go test -count=1 -run TestAdvisoryAtExactExpiryIsNoLongerActive ./internal/advisory
```

该命令已在 Docker 验证流程中连续执行并稳定复现基线故障。

## 实际错误输出

```text
expiry_boundary_test.go: expired advisories=1
```

## 期望行为

ExpiresAt 与查询时刻相等时，提示应被视为已过期并从活跃提示/公开摘要中移除；未来到期的提示仍应展示。
