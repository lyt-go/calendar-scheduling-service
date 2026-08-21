package tagexporter

import "strings"

type Exporter struct {
	Started chan<- struct{}
	Gate    <-chan struct{}
	Output  chan<- string
}

func (e *Exporter) WriteAsync(tags []string) {
	go func() {
		e.Started <- struct{}{}
		<-e.Gate
		e.Output <- strings.Join(tags, ",")
	}()
}
