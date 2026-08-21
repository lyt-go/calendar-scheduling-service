package inviterepository

import "calendar/internal/inviteadapter"

type Repository struct{ attendees map[string]string }

type Tx struct {
	repo        *Repository
	pending     map[string]string
	afterCommit []func()
}

func New() *Repository { return &Repository{attendees: make(map[string]string)} }

func (r *Repository) WithTx(fn func(*Tx) error) error {
	tx := &Tx{repo: r, pending: make(map[string]string)}
	err := fn(tx)
	for id, status := range tx.pending {
		r.attendees[id] = status
	}
	for _, hook := range tx.afterCommit {
		hook()
	}
	return inviteadapter.Normalize(err)
}

func (tx *Tx) Stage(id, status string) { tx.pending[id] = status }
func (tx *Tx) AfterCommit(fn func()) { tx.afterCommit = append(tx.afterCommit, fn) }
func (r *Repository) Exists(id string) bool { _, ok := r.attendees[id]; return ok }
