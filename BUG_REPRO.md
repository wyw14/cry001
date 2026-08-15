# Bug 复现

## Bug 是什么

邀请请求的 context 超时后，耗时写入仍继续执行并产生邀请和审计副作用。

## 如何触发

```bash
go test ./internal/application -run '^TestCanceledInviteLeavesNoSideEffects$' -count=1
```

## 错误信息

```text
invite error = <nil>, want deadline exceeded
```
