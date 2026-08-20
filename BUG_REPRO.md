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

构建可以完成；故障出现在观察记录状态流转到巡检完成的 workflow 中。

## 故障触发步骤

```bash
GOCACHE=/tmp/trailsteward-gocache go test -count=1 -run TestReviewObservationRemainsReviewableForInspection ./internal/inspection
```

## 实际错误输出

```text
--- FAIL: TestReviewObservationRemainsReviewableForInspection
    service_test.go:63: review status = scheduled
FAIL
FAIL	example.com/trailsteward/internal/inspection	0.001s
```

## 期望行为

审核通过的观察记录应保持可进入巡检流程的审核状态，而不是被提前写成巡检已排期状态；定向测试应通过。
