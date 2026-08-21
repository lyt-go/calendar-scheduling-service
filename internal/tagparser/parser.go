package tagparser

type Parser struct{ buffer []string }

func New() *Parser { return &Parser{buffer: make([]string, 0, 8)} }

func (p *Parser) Parse(values []string) []string {
	p.buffer = p.buffer[:0]
	p.buffer = append(p.buffer, values...)
	return p.buffer
}
