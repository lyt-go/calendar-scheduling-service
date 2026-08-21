package tagcache

type Cache struct{ entries map[string][]string }

func New() *Cache { return &Cache{entries: make(map[string][]string)} }

func (c *Cache) Put(key string, tags []string) { c.entries[key] = tags }

func (c *Cache) Get(key string) []string { return c.entries[key] }
