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

构建可以完成；故障出现在带取消信号的步道摘要请求处理链路中。

## 故障触发步骤

```bash
GOCACHE=/tmp/trailsteward-gocache go test -count=1 -run TestCanceledSummaryRequestStopsBeforeResponse ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestCanceledSummaryRequestStopsBeforeResponse
    request_context_test.go:24: canceled request unexpectedly returned 200
FAIL
FAIL	example.com/trailsteward/internal/httpapi	0.002s
```

## 期望行为

请求上下文已经取消时，摘要请求应停止处理并返回取消对应的错误/状态；正常未取消请求仍应返回摘要成功响应。
