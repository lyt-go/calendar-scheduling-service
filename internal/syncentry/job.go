package syncentry

import "context"

type Job struct {
	Context context.Context
	ID      string
}

// New 构造一个同步任务。传入的 ctx 被保留在 Job 中，取消该 ctx 即可
// 中止后续的重试调度与结果产出，因此绝不能用 context.Background() 替换。
func New(ctx context.Context, id string) Job {
	if ctx == nil {
		ctx = context.Background()
	}
	return Job{Context: ctx, ID: id}
}
