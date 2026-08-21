# Bug 是什么

两批标签导入重叠时，第二批会覆盖第一批响应、缓存和异步导出内容。

# 如何触发

```bash
go test ./internal/tagservice -run '^TestOverlappingTagImportsKeepIndependentSnapshots$' -count=1
```

# 错误信息

`first response changed after the second import: got [holiday travel] want [planning review]`

`planning cache was overwritten by the next request: got [holiday travel] want [planning review]`

`asynchronous export wrote "holiday,travel"; want planning,review`
