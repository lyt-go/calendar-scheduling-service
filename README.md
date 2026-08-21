# Calendar 日历日程服务

纯 Go 标准库实现的日历日程管理后端服务。

## 运行方式

```bash
cd origin
go build ./cmd/server
./server
```

默认监听 `:8080`，可通过环境变量 `PORT` 或 `ADDR` 修改。

## API 列表

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/users | 创建用户 |
| GET | /api/users | 用户列表（支持 keyword/status 筛选） |
| GET | /api/users/{id} | 获取用户 |
| PUT | /api/users/{id} | 更新用户 |
| DELETE | /api/users/{id} | 删除用户 |
| POST | /api/calendars | 创建日历 |
| GET | /api/calendars | 日历列表（支持 owner_id/keyword 筛选） |
| GET | /api/calendars/{id} | 获取日历 |
| PUT | /api/calendars/{id} | 更新日历 |
| DELETE | /api/calendars/{id} | 删除日历 |
| POST | /api/events | 创建事件（含冲突检测） |
| GET | /api/events | 事件列表（支持 calendar_id/status/keyword 筛选） |
| GET | /api/events/{id} | 获取事件 |
| PUT | /api/events/{id} | 更新事件（含冲突检测） |
| DELETE | /api/events/{id} | 删除事件 |
| POST | /api/events/{id}/confirm | 确认事件 |
| POST | /api/events/{id}/cancel | 取消事件 |
| POST | /api/events/batch-cancel | 批量取消某天事件 |
| POST | /api/recurrences | 创建重复规则 |
| GET | /api/recurrences | 重复规则列表 |
| GET | /api/recurrences/{id} | 获取重复规则 |
| PUT | /api/recurrences/{id} | 更新重复规则 |
| DELETE | /api/recurrences/{id} | 删除重复规则 |
| POST | /api/events/{id}/occurrences | 生成未来发生时间点列表 |
| POST | /api/reminders | 创建提醒 |
| GET | /api/reminders | 提醒列表 |
| GET | /api/reminders/{id} | 获取提醒 |
| PUT | /api/reminders/{id} | 更新提醒 |
| DELETE | /api/reminders/{id} | 删除提醒 |
| POST | /api/attendees | 添加参与者 |
| GET | /api/attendees | 参与者列表 |
| GET | /api/attendees/{id} | 获取参与者 |
| PUT | /api/attendees/{id} | 更新参与者状态 |
| DELETE | /api/attendees/{id} | 删除参与者 |
| POST | /api/attendees/{id}/accept | 接受邀请 |
| POST | /api/attendees/{id}/decline | 拒绝邀请 |
| POST | /api/attendees/batch-respond | 批量应答参与者 |
| GET | /api/stats/calendar-events | 按日历事件数统计 |
| GET | /api/stats/event-status | 按事件状态分布统计 |
| GET | /api/stats/event-day-distribution | 按天事件分布 |
| GET | /api/stats/event-week-distribution | 按周事件分布 |
| GET | /api/stats/attendee-acceptance | 参与者接受率统计 |

所有列表接口支持分页参数 `?page=1&size=20`。
