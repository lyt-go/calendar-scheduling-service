# Bug 是什么

三项日程批量导入只保存前两项，却报告成功；审计数量错误，返回后句柄仍被占用。

# 如何触发

```bash
go test ./internal/batchimport -run '^TestCalendarBatchImportsEveryItemAndReleasesHandles$' -count=1
```

# 错误信息

`import reported success with stored names [standup review]; want [standup review retro]`

`success audit recorded 1 items; want 3`

`batch returned with 2 handles still in use`
