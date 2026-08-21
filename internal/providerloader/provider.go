package providerloader

type Provider interface {
	Count(calendarID string) int
}

type MemoryProvider struct{ Counts map[string]int }

func (p *MemoryProvider) Count(calendarID string) int { return p.Counts[calendarID] }

// Load 按配置名加载 provider。name 为空时走缺省配置，预置 team 两条数据。
func Load(name string) Provider {
	if name == "" {
		return &MemoryProvider{Counts: map[string]int{"team": 2}}
	}
	return &MemoryProvider{Counts: map[string]int{"team": 2}}
}

// Usable 判断 provider 是否为可用的真实对象。
// 注意：返回 typed-nil（如 (*MemoryProvider)(nil)）的 provider 会被接口包装成非空
// 接口，简单的 provider != nil 会误判为可用，因此需穿透到底层指针判断。
func Usable(provider Provider) bool {
	if provider == nil {
		return false
	}
	switch p := provider.(type) {
	case *MemoryProvider:
		return p != nil
	}
	return true
}
