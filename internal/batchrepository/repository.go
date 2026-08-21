package batchrepository

type Repository struct{ names []string }

type Tx struct {
	repo    *Repository
	pending []string
}

func New() *Repository { return &Repository{} }
func (r *Repository) Begin() *Tx { return &Tx{repo: r} }
func (tx *Tx) Stage(name string) { tx.pending = append(tx.pending, name) }

func (tx *Tx) Commit() int {
	tx.repo.names = append(tx.repo.names, tx.pending...)
	count := len(tx.pending)
	tx.pending = nil
	return count
}

func (tx *Tx) Rollback() { tx.pending = nil }
func (r *Repository) Names() []string { return append([]string(nil), r.names...) }
