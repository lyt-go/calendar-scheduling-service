package providerloader

type Provider interface {
	Count(calendarID string) int
}

type MemoryProvider struct{ Counts map[string]int }

func (p *MemoryProvider) Count(calendarID string) int { return p.Counts[calendarID] }

func Load(name string) Provider {
	if name == "" {
		var provider *MemoryProvider
		return provider
	}
	return &MemoryProvider{Counts: map[string]int{"team": 2}}
}

func Usable(provider Provider) bool { return provider != nil }
