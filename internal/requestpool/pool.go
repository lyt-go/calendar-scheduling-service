package requestpool

type Meta struct {
	UserID    string
	RequestID string
}

type Pool struct{ items chan *Meta }

func New() *Pool {
	items := make(chan *Meta, 1)
	items <- &Meta{}
	return &Pool{items: items}
}

func (p *Pool) Get() *Meta { return <-p.items }

func (p *Pool) Put(meta *Meta) { p.items <- meta }
