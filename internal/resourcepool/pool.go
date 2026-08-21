package resourcepool

import "errors"

var ErrExhausted = errors.New("calendar import handles exhausted")

type Pool struct {
	limit int
	inUse int
}

type Handle struct {
	pool   *Pool
	closed bool
}

func New(limit int) *Pool { return &Pool{limit: limit} }

func (p *Pool) Acquire() (*Handle, error) {
	if p.inUse >= p.limit {
		return nil, ErrExhausted
	}
	p.inUse++
	return &Handle{pool: p}, nil
}

func (h *Handle) Close() error {
	if h.closed {
		return nil
	}
	h.closed = true
	h.pool.inUse--
	return nil
}

func (p *Pool) InUse() int { return p.inUse }
