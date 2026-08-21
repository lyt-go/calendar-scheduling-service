# Bug 是什么

后台刷新会并发改写已发布的日历视图和缓存，调用方还可通过返回引用修改仓储内容。

# 如何触发

```bash
go test -race ./internal/availabilityservice -run '^TestBackgroundRefreshDoesNotMutatePublishedCalendarViews$' -count=1
```

# 错误信息

`WARNING: DATA RACE`

`published UI view changed to "refreshed" revision 2`

`store internal view escaped to caller as "external-change"`
