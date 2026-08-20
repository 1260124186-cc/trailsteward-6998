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

构建可以完成；故障出现在巡检完成失败时关闭观察记录的 workflow 中。

## 故障触发步骤

```bash
GOCACHE=/tmp/trailsteward-gocache go test -count=1 -run TestFailedCompletionDoesNotCloseObservation ./internal/inspection
```

## 实际错误输出

```text
--- FAIL: TestFailedCompletionDoesNotCloseObservation
    atomicity_test.go:45: failed completion closed observation obs-0001
FAIL
FAIL	example.com/trailsteward/internal/inspection	0.001s
```

## 期望行为

巡检完成操作如果因无效巡检结果失败，不应留下观察记录已关闭的部分状态写入；有效观察记录应保持可继续处理的状态。
