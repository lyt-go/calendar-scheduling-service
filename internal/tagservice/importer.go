package tagservice

import (
	"calendar/internal/tagcache"
	"calendar/internal/tagexporter"
	"calendar/internal/tagparser"
)

type Importer struct {
	parser   *tagparser.Parser
	cache    *tagcache.Cache
	exporter *tagexporter.Exporter
}

func New(parser *tagparser.Parser, cache *tagcache.Cache, exporter *tagexporter.Exporter) *Importer {
	return &Importer{parser: parser, cache: cache, exporter: exporter}
}

func (i *Importer) Import(key string, raw []string, export bool) []string {
	tags := i.parser.Parse(raw)
	i.cache.Put(key, tags)
	if export {
		i.exporter.WriteAsync(tags)
	}
	return tags
}
