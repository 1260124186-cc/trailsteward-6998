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
docker build -f .docker-bug/benzhi.Dockerfile -t go-trailsteward__010-bug:20260820 .docker-bug
```

该 Docker 构建已在本机完成，镜像内 `go build ./...` 通过；故障位于巡检完成时的关联观察错误处理。

## 故障触发步骤

在同一份埋错源码的 `env/` 目录内执行定向复现命令：

```bash
cd 2026-08-20/trailsteward__010/env
GOCACHE=/tmp/trailsteward-gocache go test -count=1 -run TestCompletionDoesNotPersistWhenLinkedObservationIsMissing ./internal/inspection
```

该命令已在 Docker 验证流程中连续执行并稳定复现基线故障。

## 实际错误输出

```text
error_propagation_test.go: completion should report missing linked observation
```

## 期望行为

引用不存在观察记录的巡检完成请求应返回错误且不持久化 completed 状态；关联记录完整时仍应正常完成并关闭观察。
