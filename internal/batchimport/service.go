package batchimport

import (
	"calendar/internal/batchaudit"
	"calendar/internal/batchrepository"
	"calendar/internal/resourcepool"
)

type Service struct {
	pool  *resourcepool.Pool
	repo  *batchrepository.Repository
	audit *batchaudit.Recorder
}

func New(pool *resourcepool.Pool, repo *batchrepository.Repository, audit *batchaudit.Recorder) *Service {
	return &Service{pool: pool, repo: repo, audit: audit}
}

func (s *Service) Import(names []string) (err error) {
	tx := s.repo.Begin()
	defer func() {
		// 任一项获取资源失败则回滚，不提交、不计入成功统计。
		if err != nil {
			tx.Rollback()
			return
		}
		committed := tx.Commit()
		s.audit.RecordCommitted(committed)
	}()
	for _, name := range names {
		handle, acquireErr := s.pool.Acquire()
		if acquireErr != nil {
			return acquireErr
		}
		tx.Stage(name)
		// 每项入暂存后立即归还句柄，避免循环累积占用导致后续项获取失败。
		handle.Close()
	}
	return nil
}
