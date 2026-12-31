package ui

import "github.com/charmbracelet/x/ansi"

type keyHint struct {
	keys string
	text string
}

type keyLine []keyHint

// draw shows the hints from the first one on, as many as there is room for.
func (l keyLine) draw(c *canvas, x, y, width int) {
	end := x + width
	for _, hint := range l {
		if x+ansi.StringWidth(hint.keys)+1+ansi.StringWidth(hint.text) > end {
			return
		}
		x = c.put(x, y, hint.keys, style{bold: true})
		x = c.put(x+1, y, hint.text, style{fg: dim}) + 3
	}
}
