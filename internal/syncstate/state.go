package syncstate

type State struct{ counts map[string]int }

func New() *State { return &State{counts: map[string]int{}} }
func (s *State) Ready() bool { return s != nil && s.counts != nil }
func (s *State) Put(id string, count int) { s.counts[id] = count }

func (s *State) Get(id string) (int, bool) {
	if s == nil {
		return 0, false
	}
	count, ok := s.counts[id]
	return count, ok
}
