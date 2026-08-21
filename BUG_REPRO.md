# Bug 是什么

日历同步取消后仍执行重试并发布旧结果，任务完成后活动计数也没有归零。

# 如何触发

```bash
go test ./internal/syncdispatcher -run '^TestCanceledCalendarSyncStopsBeforeRetryAndShutdown$' -count=1
```

# 错误信息

`canceled sync ran 2 attempts; want 1`

`canceled sync published 1 stale results; want 0`

`shutdown still sees 1 active sync workers`
