# Bug 复现

## Bug 是什么

普通空间成员能够在搜索结果、活动流和统计数据中观察到其他成员的私有卡片。

## 如何触发

在包含公开、空间内和私有卡片的工作空间中，以非创建者的普通成员身份执行：

```bash
go test ./internal/application -run '^TestWorkspaceViewsRespectCardVisibility$' -count=1
```

## 错误信息

```text
search leaked or hid cards: got 3, want 2
```
