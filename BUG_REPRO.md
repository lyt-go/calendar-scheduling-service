# Bug 是什么

批量邀请在 worker 完成前报告结束，回执为空，稍后恢复的邀请被丢弃。

# 如何触发

```bash
go test -race ./internal/coordinator -run '^TestBatchWaitsForAllInvitationReceipts$' -count=1
```

# 错误信息

`batch reported completion before workers were released`

`batch returned 0 receipts; want 3`

`invitation for b@example.com was dropped after completion was reported`
