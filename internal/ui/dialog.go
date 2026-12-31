package ui

import tea "github.com/charmbracelet/bubbletea"

// dialog is a box in the middle of the screen that gets all keys while it is open.
type dialog interface {
	draw(c *canvas)
	press(key string) tea.Cmd
}

func middle(c *canvas, width, height int) rect {
	width, height = min(width, c.width), min(height, c.height)
	return rect{(c.width - width) / 2, (c.height - height) / 2, width, height}
}
