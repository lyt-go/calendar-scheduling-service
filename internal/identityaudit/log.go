package identityaudit

import (
	"fmt"
	"sync"

	"calendar/internal/requestpool"
)

type Log struct {
	mu      sync.Mutex
	pending []*requestpool.Meta
}

func (l *Log) Append(meta *requestpool.Meta) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pending = append(l.pending, meta)
}

func (l *Log) Entries() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	result := make([]string, 0, len(l.pending))
	for _, meta := range l.pending {
		result = append(result, fmt.Sprintf("%s/%s", meta.UserID, meta.RequestID))
	}
	return result
}
