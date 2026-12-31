package ui

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/rivo/uniseg"
)

const (
	black     = "0"
	red       = "1"
	green     = "2"
	yellow    = "3"
	accent    = "4"
	cyan      = "6"
	white     = "15"
	pink      = "212"
	cursorRow = "237"
	cursorOff = "235"
	faint     = "240"
	dim       = "246"
)

type style struct {
	fg   string
	bg   string
	bold bool
}

type rect struct {
	x, y, w, h int
}

type cell struct {
	text  string
	style style
}

// canvas is a grid of terminal cells. A character that is two cells wide has its text in the first
// cell, and the second cell has no text.
type canvas struct {
	width, height int
	cells         []cell
}

func newCanvas(width, height int) *canvas {
	c := &canvas{width: width, height: height, cells: make([]cell, width*height)}
	c.clear(rect{0, 0, width, height})
	return c
}

// put writes text and returns the column after it. An empty background keeps the background of the cells.
func (c *canvas) put(x, y int, text string, s style) int {
	text, state := c.printable(text), -1
	for text != "" {
		var cluster string
		var width int
		cluster, text, width, state = uniseg.FirstGraphemeClusterInString(text, state)
		if width == 0 {
			continue
		}
		c.set(x, y, cluster, width, s)
		x += width
	}
	return x
}

func (c *canvas) paint(r rect, bg string) {
	c.each(r, func(cell *cell) { cell.style.bg = bg })
}

func (c *canvas) clear(r rect) {
	c.each(r, func(cell *cell) { *cell = newCell })
}

func (c *canvas) box(r rect, title, note, colour string) {
	c.clear(r)
	border, name := style{fg: colour}, style{fg: colour, bold: true}
	if colour == faint {
		name.fg = ""
	}
	line := strings.Repeat("─", max(0, r.w-2))
	c.put(r.x, r.y, "╭"+line+"╮", border)
	for y := r.y + 1; y < r.y+r.h-1; y++ {
		c.put(r.x, y, "│", border)
		c.put(r.x+r.w-1, y, "│", border)
	}
	c.put(r.x, r.y+r.h-1, "╰"+line+"╯", border)
	end := c.put(r.x+2, r.y, " "+cut(title, r.w-6)+" ", name)
	if start := r.x + r.w - ansi.StringWidth(note) - 4; note != "" && start > end {
		c.put(start, r.y, " "+note+" ", style{fg: dim})
	}
}

func (c *canvas) String() string {
	var out strings.Builder
	for y := range c.height {
		if y > 0 {
			out.WriteByte('\n')
		}
		row := c.cells[y*c.width : (y+1)*c.width]
		for start := 0; start < len(row); {
			var run strings.Builder
			end := start
			for ; end < len(row) && row[end].style == row[start].style; end++ {
				run.WriteString(row[end].text)
			}
			out.WriteString(row[start].style.render(run.String()))
			start = end
		}
	}
	return out.String()
}

func (c *canvas) set(x, y int, text string, width int, s style) {
	if y < 0 || y >= c.height || x < 0 || x+width > c.width {
		return
	}
	for i := x; i < x+width; i++ {
		c.release(i, y)
		target := &c.cells[y*c.width+i]
		if s.bg == "" {
			target.style = style{fg: s.fg, bg: target.style.bg, bold: s.bold}
		} else {
			target.style = s
		}
		target.text = ""
	}
	c.cells[y*c.width+x].text = text
}

// release replaces a wide character with spaces before a write covers one half of it.
func (c *canvas) release(x, y int) {
	row := c.cells[y*c.width : (y+1)*c.width]
	first := x
	for first > 0 && row[first].text == "" {
		first--
	}
	row[first].text = " "
	for i := first + 1; i < len(row) && row[i].text == ""; i++ {
		row[i].text = " "
	}
}

func (c *canvas) each(r rect, change func(*cell)) {
	for y := max(0, r.y); y < min(c.height, r.y+r.h); y++ {
		for x := max(0, r.x); x < min(c.width, r.x+r.w); x++ {
			change(&c.cells[y*c.width+x])
		}
	}
}

// printable keeps the text of an event from changing the terminal: other people write the titles.
func (c *canvas) printable(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsControl(r):
			return ' '
		case r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			return -1
		}
		return r
	}, ansi.Strip(text))
}

var newCell = cell{text: " "}

func (s style) render(text string) string {
	out := lipgloss.NewStyle().Bold(s.bold)
	if s.fg != "" {
		out = out.Foreground(lipgloss.Color(s.fg))
	}
	if s.bg != "" {
		out = out.Background(lipgloss.Color(s.bg))
	}
	return out.Render(text)
}

func filled(colour string) style {
	// WCAG: on a background of this luminance, black text and white text have the same contrast.
	const equalContrast = 0.179
	background, err := colorful.Hex(colour)
	if err != nil {
		return style{fg: black, bg: dim}
	}
	if _, luminance, _ := background.Xyz(); luminance < equalContrast {
		return style{fg: white, bg: colour}
	}
	return style{fg: black, bg: colour}
}

func cursorColour(focused bool) string {
	if focused {
		return cursorRow
	}
	return cursorOff
}

func cut(text string, width int) string {
	return ansi.Truncate(text, max(0, width), "…")
}

func count(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + one + "s"
}
