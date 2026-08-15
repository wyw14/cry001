# Bug 复现

## Bug 是什么

相同幂等键的并发卡片创建请求会执行多次写入，并返回不同卡片 ID。

## 如何触发

```bash
go test -race ./internal/application -run '^TestRepeatedCreateReturnsSingleCard$' -count=1
```

## 错误信息

```text
idempotent requests returned different IDs
```
