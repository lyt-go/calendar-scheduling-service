# Bug 是什么

取消日历同步后，重试仍会提交已取消的作业；随后的新请求还会继承上一请求的取消状态。

# 如何触发

```bash
go test ./internal/dispatch -run '^TestAbortThenFreshRequestKeepsSeparateLifetimes$' -count=1
```

# 错误信息

`canceled calendar sync returned <nil>; want cancellation`
