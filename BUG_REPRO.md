# 故障复现

## 项目与标准命令

本项目是区域步道巡护协调服务，使用 Go 工具链运行。

```bash
go build ./...
go test ./...
```

## 环境构建与编译

```bash
go build ./...
```

构建可以完成；故障出现在并发创建观察记录时的 ID 分配与存储 workflow 中。

## 故障触发步骤

```bash
GOCACHE=/tmp/trailsteward-gocache go test -race -count=1 -run TestConcurrentObservationCreationKeepsIDsUnique ./internal/store
```

## 实际错误输出

```text
--- FAIL: TestConcurrentObservationCreationKeepsIDsUnique
    concurrency_test.go:37: duplicate observation id obs-0004
    testing.go:1712: race detected during execution of test
FAIL
FAIL	example.com/trailsteward/internal/store	0.0xxs
```

## 期望行为

并发创建观察记录应为每条记录分配唯一 ID，且 `-race` 不应报告数据竞争或并发 map 错误。
