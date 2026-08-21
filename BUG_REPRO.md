# Bug 是什么

参与者业务拒绝被当作可重试错误，拒绝记录仍被提交并重复发送通知。

# 如何触发

```bash
go test ./internal/responseflow -run '^TestPolicyDeclineRollsBackWithoutRetryingNotifications$' -count=1
```

# 错误信息

`decline returned unclassified error invitation declined by policy`

`rejected attendee was committed instead of rolled back`

`rejected operation sent 2 notifications; want 0`
