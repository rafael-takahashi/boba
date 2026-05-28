package tui

import "fmt"

func (a App) errorLine() string {
	if a.lastErr == nil {
		return ""
	}
	body := fmt.Sprintf(" ! %s — press any key to dismiss", a.lastErr.Error())
	return errorLineStyle.Width(a.width).Render(body)
}
