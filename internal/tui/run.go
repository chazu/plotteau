package tui

import (
	"fmt"

	uv "github.com/charmbracelet/ultraviolet"
)

// Run shows the interface on the terminal until the user quits.
func Run(a *App) error {
	t := uv.DefaultTerminal()
	scr := t.Screen()
	scr.EnterAltScreen()
	scr.HideCursor()
	scr.EnableBracketedPaste()

	if err := t.Start(); err != nil {
		return fmt.Errorf("start terminal: %w", err)
	}
	defer t.Stop()

	display := func() error {
		a.Draw(scr)
		scr.Render()
		return scr.Flush()
	}
	if w, h, err := t.GetSize(); err == nil && w > 0 && h > 0 {
		scr.Resize(w, h)
		if err := display(); err != nil {
			return err
		}
	}

	for ev := range t.Events() {
		switch ev := ev.(type) {
		case uv.WindowSizeEvent:
			scr.Resize(ev.Width, ev.Height)
		case uv.KeyPressEvent:
			a.HandleKey(uv.Key(ev))
		case uv.PasteEvent:
			a.HandlePaste(ev.Content)
		default:
			continue
		}
		if a.Done() {
			return nil
		}
		if err := display(); err != nil {
			return err
		}
	}
	return nil
}
