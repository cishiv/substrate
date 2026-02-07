package graph

import (
	"notes-mvp/internal/logger"
	"notes-mvp/internal/note"
	"notes-mvp/internal/parser"
)

func Build(store *note.Store) *LinkGraph {
	g := NewLinkGraph()

	notes := store.List()
	for _, n := range notes {
		loaded, err := store.GetByRelPath(n.RelPath)
		if err != nil {
			logger.Error("Graph build: failed to load note %s: %v", n.RelPath, err)
			continue
		}

		links := parser.ParseWikiLinks(loaded.Content)
		if len(links) == 0 {
			continue
		}

		targets := make([]string, 0, len(links))
		for _, link := range links {
			targets = append(targets, link.Target)

			// Build reverse mapping (backlinks) using RelPath for uniqueness
			g.InLinks[link.Target] = append(g.InLinks[link.Target], n.RelPath)
		}

		g.OutLinks[n.RelPath] = targets
	}

	return g
}
