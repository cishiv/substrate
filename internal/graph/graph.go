package graph

import "time"

type LinkGraph struct {
	OutLinks  map[string][]string // note -> notes it links to
	InLinks   map[string][]string // note -> notes that link to it (backlinks)
	BuildTime time.Time
}

func NewLinkGraph() *LinkGraph {
	return &LinkGraph{
		OutLinks:  make(map[string][]string),
		InLinks:   make(map[string][]string),
		BuildTime: time.Now(),
	}
}

func (g *LinkGraph) GetBacklinks(noteName string) []string {
	if g == nil {
		return nil
	}
	return g.InLinks[noteName]
}

func (g *LinkGraph) GetOutlinks(noteName string) []string {
	if g == nil {
		return nil
	}
	return g.OutLinks[noteName]
}
