package requestscope

import "context"

type Job struct {
	Context context.Context
	ID      string
}

func New(ctx context.Context, id string) Job {
	return Job{Context: ctx, ID: id}
}

func RetryContext(Job) context.Context {
	return context.Background()
}
