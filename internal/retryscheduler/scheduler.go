package retryscheduler

import "context"

type Scheduler struct {
	Entered   chan<- struct{}
	Gate      <-chan struct{}
	scheduled int
}

func (s *Scheduler) Next(ctx context.Context) error {
	// 始终通知已进入调度，便于调用方做同步；但取消后不再推进任何调度。
	s.Entered <- struct{}{}
	select {
	case <-s.Gate:
	case <-ctx.Done():
	}
	// ctx 已取消则不计数、不产出，等价于丢弃本次重试。
	if err := ctx.Err(); err != nil {
		return err
	}
	s.scheduled++
	return nil
}

func (s *Scheduler) Count() int { return s.scheduled }
