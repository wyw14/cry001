# Bug 复现

## Bug 是什么

所有权移交在成员更新失败后留下部分提交状态，空间 owner、旧角色和新角色互相矛盾。

## 如何触发

```bash
go test ./internal/application -run '^TestOwnershipTransferFailureKeepsOriginalOwner$' -count=1
```

## 错误信息

```text
failed transfer changed state: workspace owner=target, old role=admin, target role=member
```
