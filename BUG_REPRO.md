# Bug 是什么

缺省 provider 创建的 runtime 状态未初始化，同步误报成功但数量与状态缺失，typed-nil provider 也会被接受。

# 如何触发

```bash
go test ./internal/nilsyncservice -run '^TestDefaultProviderBuildsUsableRuntimeAndPersistsSyncState$' -count=1
```

# 错误信息

`default runtime has an uninitialized sync state`

`default team sync returned 0 events; want 2`

`typed-nil provider was accepted and reported success`
