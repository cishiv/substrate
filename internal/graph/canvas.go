package graph

import "strings"

// Box drawing characters
const (
	BoxTopLeft     = '┌'
	BoxTopRight    = '┐'
	BoxBottomLeft  = '└'
	BoxBottomRight = '┘'
	BoxHorizontal  = '─'
	BoxVertical    = '│'

	ArrowUp    = '▲'
	ArrowDown  = '▼'
	ArrowLeft  = '◀'
	ArrowRight = '▶'
)

type Canvas struct {
	cells  [][]rune
	width  int
	height int
}

func NewCanvas(width, height int) *Canvas {
	cells := make([][]rune, height)
	for i := range cells {
		cells[i] = make([]rune, width)
		for j := range cells[i] {
			cells[i][j] = ' '
		}
	}
	return &Canvas{
		cells:  cells,
		width:  width,
		height: height,
	}
}

func (c *Canvas) Set(x, y int, r rune) {
	if x >= 0 && x < c.width && y >= 0 && y < c.height {
		c.cells[y][x] = r
	}
}

func (c *Canvas) SetString(x, y int, s string) {
	for i, r := range s {
		c.Set(x+i, y, r)
	}
}

func (c *Canvas) DrawBox(x, y, w, h int, label string) {
	// Top border
	c.Set(x, y, BoxTopLeft)
	for i := 1; i < w-1; i++ {
		c.Set(x+i, y, BoxHorizontal)
	}
	c.Set(x+w-1, y, BoxTopRight)

	// Sides
	for i := 1; i < h-1; i++ {
		c.Set(x, y+i, BoxVertical)
		c.Set(x+w-1, y+i, BoxVertical)
	}

	// Bottom border
	c.Set(x, y+h-1, BoxBottomLeft)
	for i := 1; i < w-1; i++ {
		c.Set(x+i, y+h-1, BoxHorizontal)
	}
	c.Set(x+w-1, y+h-1, BoxBottomRight)

	// Label (centered in the box)
	if h >= 3 && len(label) > 0 {
		labelY := y + h/2
		maxLabelWidth := w - 2
		if len(label) > maxLabelWidth {
			label = label[:maxLabelWidth]
		}
		labelX := x + 1 + (maxLabelWidth-len(label))/2
		c.SetString(labelX, labelY, label)
	}
}

func (c *Canvas) DrawHLine(x1, x2, y int) {
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	for x := x1; x <= x2; x++ {
		c.Set(x, y, BoxHorizontal)
	}
}

func (c *Canvas) DrawVLine(x, y1, y2 int) {
	if y1 > y2 {
		y1, y2 = y2, y1
	}
	for y := y1; y <= y2; y++ {
		c.Set(x, y, BoxVertical)
	}
}

func (c *Canvas) DrawArrow(x, y int, direction rune) {
	c.Set(x, y, direction)
}

func (c *Canvas) Render() string {
	var b strings.Builder
	for i, row := range c.cells {
		b.WriteString(string(row))
		if i < len(c.cells)-1 {
			b.WriteRune('\n')
		}
	}
	return b.String()
}
