package tui

import (
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/chazu/plotteau/data"
	"github.com/chazu/plotteau/internal/plotto"
)

// newTestApp makes an app with all options off: the tool as the book gives
// it. The tests of the additions use newFullApp.
func newTestApp(t *testing.T) *App {
	t.Helper()
	a := newFullApp(t)
	a.SetOptions(PlainOptions())
	return a
}

// newFullApp makes an app with the default options.
func newFullApp(t *testing.T) *App {
	t.Helper()
	d, err := data.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := New(d, rand.New(rand.NewPCG(1, 2)))
	a.Inline = true
	a.Now = func() time.Time { return time.Date(2026, 11, 28, 21, 0, 0, 0, time.UTC) }
	a.SaveDir = t.TempDir()
	// The Masterplot of the worked example in the introduction of the book.
	a.setMasterplot(plotto.Masterplot{A: 11, B: 49, C: 2})
	return a
}

// render draws the app on a buffer and returns the text of the buffer.
func render(a *App, w, h int) string {
	buf := uv.NewScreenBuffer(w, h)
	a.Draw(buf)
	var b strings.Builder
	for y := 0; y < h; y++ {
		var row strings.Builder
		for x := 0; x < w; {
			c := buf.CellAt(x, y)
			if c == nil || c.Content == "" {
				row.WriteByte(' ')
				x++
				continue
			}
			row.WriteString(c.Content)
			if c.Width > 1 {
				x += c.Width
			} else {
				x++
			}
		}
		b.WriteString(strings.TrimRight(row.String(), " "))
		b.WriteByte('\n')
	}
	return b.String()
}

// keys sends key presses. A name such as "enter" is one key. Other text
// goes one character at a time.
func keys(a *App, names ...string) {
	special := map[string]uv.Key{
		"enter": {Code: uv.KeyEnter}, "esc": {Code: uv.KeyEscape}, "tab": {Code: uv.KeyTab},
		"up": {Code: uv.KeyUp}, "down": {Code: uv.KeyDown}, "left": {Code: uv.KeyLeft}, "right": {Code: uv.KeyRight},
		"backspace": {Code: uv.KeyBackspace}, "end": {Code: uv.KeyEnd}, "home": {Code: uv.KeyHome},
		"space": {Code: uv.KeySpace, Text: " "}, "ctrl+u": {Code: 'u', Mod: uv.ModCtrl}, "ctrl+j": {Code: 'j', Mod: uv.ModCtrl},
	}
	for _, n := range names {
		if k, ok := special[n]; ok {
			a.HandleKey(k)
			continue
		}
		for _, r := range n {
			a.HandleKey(uv.Key{Code: r, Text: string(r)})
		}
	}
}

func TestShowScreens(t *testing.T) {
	if os.Getenv("PLOTTEAU_SHOW") == "" {
		t.Skip("set PLOTTEAU_SHOW=1 to print the screens")
	}
	a := newTestApp(t)
	show := func(name string, w, h int) { t.Logf("\n=== %s (%dx%d)\n%s", name, w, h, render(a, w, h)) }
	show("masterplot", 110, 30)
	keys(a, "enter")
	show("picker", 110, 30)
	keys(a, "enter")
	show("explore", 110, 34)
	keys(a, "left", "end", "enter")
	show("after compound lead-up", 110, 34)
	keys(a, "right", "right", "enter")
	show("after carry-on", 80, 24)
	keys(a, "e")
	show("endings", 110, 30)
	keys(a, "esc", "/", "judge")
	show("search", 110, 30)
	keys(a, "esc", "c", "tr A & B")
	show("prompt", 110, 30)
	keys(a, "enter", "?")
	show("help", 110, 30)
}

func plotIDs(a *App) string {
	var ids []string
	for i := range a.plot.Entries {
		ids = append(ids, a.plot.Entries[i].Label())
	}
	return strings.Join(ids, " | ")
}

func mustContain(t *testing.T, screen string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(screen, w) {
			t.Errorf("the screen lacks %q:\n%s", w, screen)
		}
	}
}

// TestWorkedExample follows the example in the introduction of the book:
// Masterplot A 11, B 49, C 2, then Conflict 1173 and its lead-up "1187; 2f".
func TestWorkedExample(t *testing.T) {
	a := newTestApp(t)
	mustContain(t, render(a, 110, 30),
		"A 11  A Person Swayed by Pretense,",
		"B 49  assuming a fictitious character when embarking upon a certain enterprise,",
		"C  2  emerges happily from a serious entanglement.",
		"38 Conflicts exemplify this B Clause.")

	keys(a, "enter")
	if a.screen != screenPicker {
		t.Fatal("enter should open the Conflicts of the B Clause")
	}
	mustContain(t, render(a, 110, 30), "Choose the main Conflict", "1173", "A, a pretender, encounters B")

	keys(a, "enter")
	if a.screen != screenExplore || plotIDs(a) != "1173" {
		t.Fatalf("plot after the first Conflict: %q", plotIDs(a))
	}
	mustContain(t, render(a, 110, 34), "Lead-ups of 1173", "Carry-ons of 1173", "806 ch B-4 to B")

	// The compound lead-up puts two Conflicts before 1173.
	keys(a, "left", "end")
	mustContain(t, render(a, 110, 34), "1187; 2f", "Compound suggestion")
	keys(a, "enter")
	if got := plotIDs(a); got != "1187 | 2f | 1173" {
		t.Fatalf("plot after the compound lead-up: %q", got)
	}
	if a.lists[colPlot].sel != 0 {
		t.Errorf("the selection should move to the new lead-up, got %d", a.lists[colPlot].sel)
	}

	// A carry-on with a change: "1461a ch A to B" after 2a.
	keys(a, "right", "right", "enter") // carry-on 2a of 1187
	keys(a, "enter")                   // carry-on "1461a ch A to B" of 2a
	if got := plotIDs(a); got != "1187 | 2a | 1461a ch A to B | 2f | 1173" {
		t.Fatalf("plot after the carry-ons: %q", got)
	}
	mustContain(t, render(a, 110, 34), "B fights a hard battle with his")

	keys(a, "u", "u")
	if got := plotIDs(a); got != "1187 | 2f | 1173" {
		t.Fatalf("plot after two undos: %q", got)
	}
}

func TestEditEntry(t *testing.T) {
	a := newTestApp(t)
	keys(a, "enter", "enter") // 1173, a broken Conflict with two parts
	keys(a, "2")
	if got := plotIDs(a); got != "1173 -*" {
		t.Fatalf("after part 2 off: %q", got)
	}
	keys(a, "1")
	if got := plotIDs(a); got != "1173 -*" || !a.statusErr {
		t.Fatalf("the last part must stay: %q, status %q", got, a.status)
	}
	keys(a, "2", "c", "tr A & B", "enter")
	if got := plotIDs(a); got != "1173 tr A & B" {
		t.Fatalf("after transposition: %q", got)
	}
	mustContain(t, render(a, 110, 34), "B, a pretender, encounters A, who is also a pretender.")

	// A wrong change keeps the prompt open and shows the error.
	keys(a, "c", "nonsense", "enter")
	if a.overlay != overlayPrompt || !a.statusErr {
		t.Fatalf("a wrong change should keep the prompt open: overlay %d, status %q", a.overlay, a.status)
	}
	keys(a, "esc", "c", "clear", "enter")
	if got := plotIDs(a); got != "1173" {
		t.Fatalf("after clear: %q", got)
	}

	// Reorder and remove.
	keys(a, "left", "enter") // lead-up 2b before 1173
	keys(a, "right", "J")
	if got := plotIDs(a); got != "1173 | 2b" {
		t.Fatalf("after move: %q", got)
	}
	keys(a, "x")
	if got := plotIDs(a); got != "1173" {
		t.Fatalf("after remove: %q", got)
	}
	keys(a, "x")
	mustContain(t, render(a, 110, 34), "The plot is empty.")
	keys(a, "u")
	if got := plotIDs(a); got != "1173" {
		t.Fatalf("after undo of remove: %q", got)
	}
}

func TestSearchAndEndings(t *testing.T) {
	a := newTestApp(t)
	keys(a, "enter", "enter") // 1173
	keys(a, "left", "enter")  // lead-up 2b; the selection is now on 2b

	keys(a, "/", "judge")
	s := render(a, 110, 30)
	mustContain(t, s, "Search Conflicts", "4 found", "3a", "A is a judge")
	keys(a, "enter")
	if got := plotIDs(a); got != "2b | 3a | 1173" {
		t.Fatalf("a search result goes after the selected Conflict: %q", got)
	}

	// An ending goes at the end of the plot, and it terminates C 2.
	keys(a, "up", "e")
	mustContain(t, render(a, 110, 30), "endings only:", "Emerges happily from a serious entanglement")
	keys(a, "enter")
	last := a.plot.Entries[len(a.plot.Entries)-1]
	if !last.Conflict.IsTerminalFor(2) {
		t.Fatalf("the ending %s does not terminate C 2", last.Conflict.ID)
	}
	if a.lists[colPlot].sel != len(a.plot.Entries)-1 {
		t.Error("the selection should move to the ending")
	}

	// By id.
	keys(a, "/", "364d", "enter")
	if !a.plot.Contains("364d") {
		t.Fatalf("search by id did not add 364d: %q", plotIDs(a))
	}
}

func TestSaveAndMasterplot(t *testing.T) {
	a := newTestApp(t)
	keys(a, "enter", "enter", "x", "s")
	if !a.statusErr {
		t.Error("save of an empty plot should fail")
	}
	keys(a, "u", "w")
	path := a.SaveDir + "/plot-20261128-210000.md"
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, string(got), "- B 49: Assuming a fictitious character", "1. **1173.** A, a pretender, encounters B")

	// A change of the C Clause keeps the plot.
	keys(a, "m", "right", "right", "down", "enter")
	if a.screen != screenExplore || a.plot.Masterplot.C != 3 || plotIDs(a) != "1173" {
		t.Fatalf("after a change of the C Clause: screen %d, %+v, %q", a.screen, a.plot.Masterplot, plotIDs(a))
	}
}

func TestHelpAndSmallTerminal(t *testing.T) {
	a := newTestApp(t)
	keys(a, "?")
	mustContain(t, render(a, 110, 30), "How Plotto works", "originates and carries on the action")
	keys(a, "q")
	if a.overlay != overlayNone || a.Done() {
		t.Fatal("q should close the help and should not quit")
	}
	mustContain(t, render(a, 59, 15), "plotteau needs a terminal of 60 x 16 or larger")
	keys(a, "q")
	if !a.Done() {
		t.Fatal("q should quit")
	}
}

// TestDrawAllSizes draws each screen at many sizes. A wrong rectangle makes
// the draw code panic.
func TestDrawAllSizes(t *testing.T) {
	a := newTestApp(t)
	steps := [][]string{nil, {"enter"}, {"enter"}, {"left", "end", "enter"}, {"e"}, {"esc", "?"}, {"esc", "c"}, {"esc", "m"}}
	// B 62 lists all Conflicts. Go to the end of that long list too.
	steps = append(steps, []string{"end", "enter"}, []string{"n", "end"}, []string{"home"})
	for _, step := range steps {
		keys(a, step...)
		for _, size := range [][2]int{{60, 16}, {80, 24}, {100, 30}, {132, 43}, {200, 60}, {61, 17}} {
			render(a, size[0], size[1])
		}
	}
}
