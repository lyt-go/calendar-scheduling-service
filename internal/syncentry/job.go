package syncentry

import "context"

type Job struct {
	Context context.Context
	ID      string
}

func New(_ context.Context, id string) Job {
	return Job{Context: context.Background(), ID: id}
}
