package graph

type NodePosition struct {
	Name       string
	X, Y       int
	Width      int
	Height     int
	Highlighted bool
}

type Layout struct {
	Nodes  []NodePosition
	Width  int
	Height int
}

// ComputeLayout positions nodes centered on the selected note.
// Backlinks appear above, outlinks appear below.
func ComputeLayout(g *LinkGraph, centerNote string, width, height int) *Layout {
	layout := &Layout{
		Width:  width,
		Height: height,
		Nodes:  []NodePosition{},
	}

	if g == nil {
		return layout
	}

	backlinks := g.GetBacklinks(centerNote)
	outlinks := g.GetOutlinks(centerNote)

	// Calculate node dimensions
	boxHeight := 3
	minBoxWidth := 8
	padding := 2

	// Calculate center node position
	centerWidth := max(len(centerNote)+4, minBoxWidth)
	centerX := (width - centerWidth) / 2
	centerY := height / 2

	// Add center node
	layout.Nodes = append(layout.Nodes, NodePosition{
		Name:        centerNote,
		X:           centerX,
		Y:           centerY,
		Width:       centerWidth,
		Height:      boxHeight,
		Highlighted: true,
	})

	// Place backlinks above center
	if len(backlinks) > 0 {
		backlinkY := centerY - boxHeight - 2
		totalWidth := 0
		widths := make([]int, len(backlinks))
		for i, bl := range backlinks {
			widths[i] = max(len(bl)+4, minBoxWidth)
			totalWidth += widths[i]
		}
		totalWidth += (len(backlinks) - 1) * padding

		startX := max((width-totalWidth)/2, 0)

		currentX := startX
		for i, bl := range backlinks {
			if backlinkY >= 0 && currentX+widths[i] <= width {
				layout.Nodes = append(layout.Nodes, NodePosition{
					Name:   bl,
					X:      currentX,
					Y:      backlinkY,
					Width:  widths[i],
					Height: boxHeight,
				})
			}
			currentX += widths[i] + padding
		}
	}

	// Place outlinks below center
	if len(outlinks) > 0 {
		outlinkY := centerY + boxHeight + 2
		totalWidth := 0
		widths := make([]int, len(outlinks))
		for i, ol := range outlinks {
			widths[i] = max(len(ol)+4, minBoxWidth)
			totalWidth += widths[i]
		}
		totalWidth += (len(outlinks) - 1) * padding

		startX := max((width-totalWidth)/2, 0)

		currentX := startX
		for i, ol := range outlinks {
			if outlinkY+boxHeight <= height && currentX+widths[i] <= width {
				layout.Nodes = append(layout.Nodes, NodePosition{
					Name:   ol,
					X:      currentX,
					Y:      outlinkY,
					Width:  widths[i],
					Height: boxHeight,
				})
			}
			currentX += widths[i] + padding
		}
	}

	return layout
}

