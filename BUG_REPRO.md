# Bug 是什么

异步日历同步与下一请求复用身份对象后，首个请求的下游身份和审计记录会串到第二个用户。

# 如何触发

```bash
go test ./internal/identitymiddleware -run '^TestAsyncCalendarSyncKeepsOriginalRequestIdentity$' -count=1
```

# 错误信息

`alice sync reached downstream as "bob/req-2"`

`audit identities are [bob/req-2 bob/req-2]; want [bob/req-2 alice/req-1]`
