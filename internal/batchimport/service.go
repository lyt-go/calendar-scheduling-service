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
		committed := tx.Commit()
		s.audit.RecordCommitted(committed)
		err = nil
	}()
	for _, name := range names {
		handle, acquireErr := s.pool.Acquire()
		if acquireErr != nil {
			return acquireErr
		}
		defer handle.Close()
		tx.Stage(name)
	}
	return nil
}
