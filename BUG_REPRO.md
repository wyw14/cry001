# Bug 复现

## Bug 是什么

一次性刷新令牌在并发请求下可以被重复消费，导致同一旧令牌产生多组新令牌。

## 如何触发

```bash
go test -race ./internal/application -run '^TestRefreshOnlyOneConcurrentRotationSucceeds$' -count=1
```

## 错误信息

```text
refresh token rotated 24 times, want exactly 1
```
