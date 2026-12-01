package tui

import (
	"os"
	"testing"
)

// TestShowIdeas prints the screens of the additions.
func TestShowIdeas(t *testing.T) {
	if os.Getenv("PLOTTEAU_SHOW") == "" {
		t.Skip("set PLOTTEAU_SHOW=1 to print the screens")
	}
	a := newFullApp(t)
	show := func(name string, w, h int) { t.Logf("\n=== %s (%dx%d)\n%s", name, w, h, render(a, w, h)) }
	keys(a, "enter", "enter")
	keys(a, "left", "enter", "right", "right", "right", "enter", "left")
	show("explore", 120, 40)
	keys(a, "i", "Mara sells forged permits at the ferry office.", "enter")
	keys(a, "C", "enter", "Mara, she, a customs clerk", "enter", "esc")
	keys(a, "t", "r", "esc", "f")
	show("explore with note, cast, setting, fork", 120, 40)
	keys(a, "a")
	show("questions", 120, 34)
	keys(a, "esc", "C")
	show("cast", 120, 30)
	keys(a, "esc", "U")
	show("unmask", 120, 30)
	keys(a, "esc", "v", "down")
	show("pov", 120, 34)
	keys(a, "tab")
	show("pov whole", 120, 34)
	keys(a, "esc", "t")
	show("setting", 120, 30)
	keys(a, "esc", "home", "b")
	show("bridge next", 120, 40)
	keys(a, "tab")
	show("bridge ending", 120, 40)
	keys(a, "esc", "B")
	show("branches", 120, 30)
	keys(a, "esc", "L")
	show("alike", 120, 30)
	keys(a, "esc", "O")
	show("options", 120, 34)
	keys(a, "esc", "q")
	show("quit", 100, 24)
}
