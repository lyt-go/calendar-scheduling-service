# Bug 是什么

预订重试成功后产生重复扣款，列表仍为待处理，首轮延迟回调还会把确认状态改成失败。

# 如何触发

```bash
go test ./internal/bookingservice -run '^TestRetrySuccessSurvivesDelayedFirstAttempt$' -count=1
```

# 错误信息

`booking produced 2 charge side effects; want 1`

`list summary is "pending" while detail is confirmed`

`delayed first-attempt callback changed confirmed detail to "failed"`
