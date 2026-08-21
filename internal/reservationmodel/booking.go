package reservationmodel

const (
	Pending   = "pending"
	Confirmed = "confirmed"
	Failed    = "failed"
)

type Booking struct {
	ID      string
	State   string
	Attempt int
}

func New(id string) *Booking { return &Booking{ID: id, State: Pending} }

func (b *Booking) Apply(attempt int, state string) bool {
	b.Attempt = attempt
	b.State = state
	return true
}

func (b *Booking) Clone() *Booking {
	copy := *b
	return &copy
}
