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

构建可以完成；故障出现在步道安全 advisory 的时效校验链路中。

## 故障触发步骤

```bash
GOCACHE=/tmp/trailsteward-gocache go test -count=1 -run TestExpiredAdvisoryIsRejected ./internal/advisory
```

## 实际错误输出

```text
--- FAIL: TestExpiredAdvisoryIsRejected
    expiry_test.go:19: expired advisory was accepted
FAIL
FAIL	example.com/trailsteward/internal/advisory	0.001s
```

## 期望行为

已经过期的安全 advisory 不应被接受或进入有效 advisory 集合；定向测试应通过。
