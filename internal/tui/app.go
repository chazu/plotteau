// Package tui is the terminal interface of plotteau. It draws with
// ultraviolet.
package tui

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/ultraviolet/screen"

	"github.com/chazu/plotteau/internal/plotto"
)

type screenID int

const (
	screenMasterplot screenID = iota
	screenPicker
	screenExplore
)

type overlayID int

const (
	overlayNone overlayID = iota
	overlayHelp
	overlaySearch
	overlayPrompt
)

// The columns of the explore screen.
const (
	colLeadUps = iota
	colPlot
	colCarryOns
)

// App holds the state of the interface. It has no terminal of its own:
// Draw paints any screen, and HandleKey takes one key at a time. This lets a
// test drive the interface with a buffer.
type App struct {
	d   *plotto.Dataset
	rng *rand.Rand

	screen  screenID
	overlay overlayID
	quit    bool

	// Masterplot screen: one list for each Clause.
	mpCol   int
	mpLists [3]listState

	// Picker screen: the Conflicts of the B Clause.
	pickFor   int
	pickItems []*plotto.Conflict
	pick      listState

	// Explore screen.
	plot  *plotto.Plot
	undo  []*plotto.Plot
	col   int
	lists [3]listState

	search     searchState
	prompt     promptState
	helpScroll int

	status    string
	statusErr bool

	// SaveDir is the directory for saved plots.
	SaveDir string
	// Now returns the time for the name of a saved plot.
	Now func() time.Time
}

type searchState struct {
	query    string
	terminal int
	results  []plotto.Match
	list     listState
}

type promptState struct {
	label  string
	input  string
	submit func(string) error
}

// New makes an App that starts on the Masterplot screen with a random
// Masterplot.
func New(d *plotto.Dataset, rng *rand.Rand) *App {
	a := &App{d: d, rng: rng, plot: &plotto.Plot{}, col: colPlot, Now: time.Now}
	a.setMasterplot(plotto.RandomMasterplot(d, rng))
	return a
}

// Plot returns the current plot.
func (a *App) Plot() *plotto.Plot { return a.plot }

// Done reports whether the user asked to quit.
func (a *App) Done() bool { return a.quit }

func (a *App) masterplot() plotto.Masterplot {
	return plotto.Masterplot{
		A: a.d.AClauses[a.mpLists[0].sel].Number,
		B: a.d.BClauses[a.mpLists[1].sel].Number,
		C: a.d.CClauses[a.mpLists[2].sel].Number,
	}
}

func (a *App) setMasterplot(m plotto.Masterplot) {
	for i, c := range a.d.AClauses {
		if c.Number == m.A {
			a.mpLists[0].sel = i
		}
	}
	for i, c := range a.d.BClauses {
		if c.Number == m.B {
			a.mpLists[1].sel = i
		}
	}
	for i, c := range a.d.CClauses {
		if c.Number == m.C {
			a.mpLists[2].sel = i
		}
	}
	a.plot.Masterplot = a.masterplot()
}

func (a *App) say(format string, args ...any) {
	a.status, a.statusErr = fmt.Sprintf(format, args...), false
}

func (a *App) fail(format string, args ...any) {
	a.status, a.statusErr = fmt.Sprintf(format, args...), true
}

// HandleKey applies one key press.
func (a *App) HandleKey(k uv.Key) {
	key := k.String()
	a.status = ""
	if key == "ctrl+c" {
		a.quit = true
		return
	}
	switch a.overlay {
	case overlayHelp:
		a.keyHelp(key)
		return
	case overlaySearch:
		a.keySearch(key, k.Text)
		return
	case overlayPrompt:
		a.keyPrompt(key, k.Text)
		return
	}
	switch key {
	case "q":
		a.quit = true
		return
	case "?":
		a.overlay, a.helpScroll = overlayHelp, 0
		return
	}
	switch a.screen {
	case screenMasterplot:
		a.keyMasterplot(key)
	case screenPicker:
		a.keyPicker(key)
	case screenExplore:
		a.keyExplore(key)
	}
}

// HandlePaste applies pasted text. Only the text fields take it.
func (a *App) HandlePaste(text string) {
	text = strings.Join(strings.Fields(text), " ")
	switch a.overlay {
	case overlaySearch:
		a.search.query += text
		a.runSearch()
	case overlayPrompt:
		a.prompt.input += text
	}
}

// moveKey changes a list selection for the common movement keys. It reports
// whether the key was a movement key.
func moveKey(key string, st *listState, count int) bool {
	switch key {
	case "up", "k":
		st.move(-1, count)
	case "down", "j":
		st.move(1, count)
	case "pgup":
		st.move(-5, count)
	case "pgdown":
		st.move(5, count)
	case "home", "g":
		st.sel = 0
	case "end", "G":
		st.sel = count - 1
		st.clamp(count)
	default:
		return false
	}
	return true
}

// ---- Masterplot screen ----

func (a *App) mpCount(col int) int {
	switch col {
	case 0:
		return len(a.d.AClauses)
	case 1:
		return len(a.d.BClauses)
	}
	return len(a.d.CClauses)
}

func (a *App) keyMasterplot(key string) {
	if moveKey(key, &a.mpLists[a.mpCol], a.mpCount(a.mpCol)) {
		a.plot.Masterplot = a.masterplot()
		return
	}
	switch key {
	case "left", "h", "shift+tab":
		a.mpCol = (a.mpCol + 2) % 3
	case "right", "l", "tab":
		a.mpCol = (a.mpCol + 1) % 3
	case "r":
		a.mpLists[a.mpCol].sel = a.rng.IntN(a.mpCount(a.mpCol))
		a.plot.Masterplot = a.masterplot()
	case "R":
		a.setMasterplot(plotto.RandomMasterplot(a.d, a.rng))
	case "enter":
		a.plot.Masterplot = a.masterplot()
		if len(a.plot.Entries) > 0 {
			a.screen = screenExplore
		} else {
			a.openPicker()
		}
	case "esc":
		if len(a.plot.Entries) > 0 {
			a.screen = screenExplore
		}
	}
}

// ---- Picker screen ----

func (a *App) openPicker() {
	b := a.plot.Masterplot.B
	if a.pickFor != b || a.pickItems == nil {
		a.pickFor = b
		a.pickItems = a.d.ConflictsFor(b)
		a.pick = listState{}
	}
	a.screen = screenPicker
}

func (a *App) keyPicker(key string) {
	if moveKey(key, &a.pick, len(a.pickItems)) {
		return
	}
	switch key {
	case "enter":
		if len(a.pickItems) > 0 {
			a.addConflict(a.pickItems[a.pick.sel], fmt.Sprintf("B clause %d", a.pickFor), false)
		}
	case "r":
		if len(a.pickItems) > 0 {
			a.pick.sel = a.rng.IntN(len(a.pickItems))
		}
	case "/":
		a.openSearch(0)
	case "esc", "m":
		if len(a.plot.Entries) > 0 && key == "esc" {
			a.screen = screenExplore
		} else {
			a.screen = screenMasterplot
		}
	}
}

// addConflict puts a Conflict into the plot and shows the explore screen.
// The Conflict goes after the selected entry, or at the end of the plot when
// atEnd is true.
func (a *App) addConflict(c *plotto.Conflict, origin string, atEnd bool) {
	a.snapshot()
	at := 0
	if len(a.plot.Entries) > 0 {
		at = a.lists[colPlot].sel + 1
	}
	if atEnd {
		at = len(a.plot.Entries)
	}
	a.plot.Insert(at, plotto.NewEntry(c, origin))
	a.selectEntry(at)
	a.screen, a.col = screenExplore, colPlot
	a.say("added %s", c.ID)
}

// ---- Explore screen ----

func (a *App) snapshot() {
	a.undo = append(a.undo, a.plot.Clone())
	if len(a.undo) > 200 {
		a.undo = a.undo[1:]
	}
}

func (a *App) selectEntry(i int) {
	a.lists[colPlot].sel = i
	a.lists[colPlot].clamp(len(a.plot.Entries))
	a.lists[colLeadUps] = listState{}
	a.lists[colCarryOns] = listState{}
}

// current returns the selected plot entry, or nil when the plot is empty.
func (a *App) current() *plotto.Entry {
	if len(a.plot.Entries) == 0 {
		return nil
	}
	a.lists[colPlot].clamp(len(a.plot.Entries))
	return &a.plot.Entries[a.lists[colPlot].sel]
}

// suggestions returns the suggestions of the selected entry for a column.
func (a *App) suggestions(col int) []plotto.Suggestion {
	e := a.current()
	if e == nil {
		return nil
	}
	if col == colLeadUps {
		return e.Suggestions(plotto.LeadUp)
	}
	return e.Suggestions(plotto.CarryOn)
}

func (a *App) colCount(col int) int {
	if col == colPlot {
		return len(a.plot.Entries)
	}
	return len(a.suggestions(col))
}

func (a *App) keyExplore(key string) {
	if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
		a.togglePart(int(key[0] - '0'))
		return
	}
	switch key {
	case "up", "k", "down", "j", "pgup", "pgdown", "home", "g", "end", "G":
		before := a.lists[colPlot].sel
		moveKey(key, &a.lists[a.col], a.colCount(a.col))
		if a.col == colPlot && a.lists[colPlot].sel != before {
			a.selectEntry(a.lists[colPlot].sel)
		}
	case "left", "h":
		if a.col > 0 {
			a.col--
		}
	case "right", "l":
		if a.col < 2 {
			a.col++
		}
	case "tab":
		a.col = (a.col + 1) % 3
	case "shift+tab":
		a.col = (a.col + 2) % 3
	case "enter", "space":
		switch a.col {
		case colPlot:
			a.col = colCarryOns
		default:
			a.follow(a.col, a.lists[a.col].sel)
		}
	case "r":
		col := a.col
		if col == colPlot {
			col = colCarryOns
		}
		if n := a.colCount(col); n > 0 {
			a.follow(col, a.rng.IntN(n))
		} else {
			a.fail("no suggestion to pick")
		}
	case "x", "delete", "backspace":
		a.removeEntry()
	case "K", "shift+up":
		a.moveEntry(-1)
	case "J", "shift+down":
		a.moveEntry(1)
	case "o":
		if e := a.current(); e != nil && e.OptionCount() > 0 {
			a.snapshot()
			e.CycleOption()
		} else {
			a.fail("this Conflict has no options")
		}
	case "c":
		a.openChangePrompt()
	case "e":
		a.openSearch(a.plot.Masterplot.C)
	case "/":
		a.openSearch(0)
	case "n":
		a.openPicker()
	case "m", "esc":
		a.screen = screenMasterplot
	case "u":
		a.undoLast()
	case "s":
		a.save()
	}
}

// follow adds the suggestion at index i of a column to the plot. A lead-up
// goes before the selected entry. A carry-on goes after it. The selection
// moves to the new entry, so that the user can continue along the chain.
func (a *App) follow(col, i int) {
	parent := a.current()
	sugs := a.suggestions(col)
	if parent == nil || i < 0 || i >= len(sugs) {
		a.fail("no suggestion to add")
		return
	}
	s := sugs[i]
	origin := "carry-on of " + parent.Conflict.ID
	if col == colLeadUps {
		origin = "lead-up of " + parent.Conflict.ID
	}
	entries := make([]plotto.Entry, len(s))
	for j, l := range s {
		entries[j] = a.d.Follow(parent, l, origin)
	}
	label := s.Label(a.d)
	a.snapshot()
	at := a.lists[colPlot].sel
	if col == colLeadUps {
		a.plot.Insert(at, entries...)
		a.selectEntry(at)
	} else {
		a.plot.Insert(at+1, entries...)
		a.selectEntry(at + len(entries))
	}
	a.say("added %s", label)
}

func (a *App) removeEntry() {
	e := a.current()
	if e == nil || a.col != colPlot {
		a.fail("select a Conflict in the Plot column to remove it")
		return
	}
	id := e.Conflict.ID
	a.snapshot()
	i := a.lists[colPlot].sel
	a.plot.Remove(i)
	a.selectEntry(i)
	a.say("removed %s (u to undo)", id)
}

func (a *App) moveEntry(delta int) {
	if a.current() == nil {
		return
	}
	i := a.lists[colPlot].sel
	j := i + delta
	if j < 0 || j >= len(a.plot.Entries) {
		return
	}
	a.snapshot()
	a.plot.Move(i, j)
	a.selectEntry(j)
	a.col = colPlot
}

func (a *App) togglePart(n int) {
	e := a.current()
	if e == nil {
		return
	}
	total := len(e.Conflict.Parts)
	if total < 2 {
		a.fail("%s is not a broken Conflict: it has one part", e.Conflict.ID)
		return
	}
	if n > total {
		a.fail("%s has %d parts", e.Conflict.ID, total)
		return
	}
	before := append([]int(nil), e.Parts...)
	a.snapshot()
	e.TogglePart(n)
	if fmt.Sprint(before) == fmt.Sprint(e.Parts) {
		a.undo = a.undo[:len(a.undo)-1]
		a.fail("a Conflict must keep one part")
	}
}

func (a *App) undoLast() {
	if len(a.undo) == 0 {
		a.fail("nothing to undo")
		return
	}
	a.plot = a.undo[len(a.undo)-1]
	a.undo = a.undo[:len(a.undo)-1]
	a.plot.Masterplot = a.masterplot()
	a.selectEntry(a.lists[colPlot].sel)
	a.say("undone")
}

func (a *App) save() {
	if len(a.plot.Entries) == 0 {
		a.fail("the plot is empty")
		return
	}
	name := "plot-" + a.Now().Format("20060102-150405") + ".md"
	path := name
	if a.SaveDir != "" {
		path = a.SaveDir + string(os.PathSeparator) + name
	}
	if err := os.WriteFile(path, []byte(a.plot.Markdown(a.d)), 0o644); err != nil {
		a.fail("save failed: %v", err)
		return
	}
	a.say("saved %s", path)
}

func (a *App) openChangePrompt() {
	e := a.current()
	if e == nil {
		a.fail("the plot is empty")
		return
	}
	a.prompt = promptState{
		label: "Change symbols in " + e.Conflict.ID + "  (ch A to B · tr A & B · clear)",
		submit: func(input string) error {
			e := a.current()
			if strings.EqualFold(strings.TrimSpace(input), "clear") {
				a.snapshot()
				e.Subst = nil
				return nil
			}
			changes, err := plotto.ParseModifiers(input)
			if err != nil {
				return err
			}
			a.snapshot()
			e.Subst = e.Subst.Then(plotto.NewSubst(changes))
			return nil
		},
	}
	a.overlay = overlayPrompt
}

// ---- Overlays ----

func (a *App) keyHelp(key string) {
	switch key {
	case "esc", "q", "?", "enter":
		a.overlay = overlayNone
	case "up", "k":
		a.helpScroll--
	case "down", "j", "space":
		a.helpScroll++
	case "pgup":
		a.helpScroll -= 10
	case "pgdown":
		a.helpScroll += 10
	case "home", "g":
		a.helpScroll = 0
	}
	if a.helpScroll < 0 {
		a.helpScroll = 0
	}
}

func (a *App) keyPrompt(key, text string) {
	switch key {
	case "esc":
		a.overlay = overlayNone
	case "enter":
		if err := a.prompt.submit(a.prompt.input); err != nil {
			a.fail("%v", err)
			return
		}
		a.overlay = overlayNone
	case "backspace":
		a.prompt.input = dropLast(a.prompt.input)
	case "ctrl+u":
		a.prompt.input = ""
	default:
		if text != "" {
			a.prompt.input += text
		}
	}
}

func (a *App) openSearch(terminal int) {
	a.search = searchState{terminal: terminal}
	a.runSearch()
	a.overlay = overlaySearch
}

func (a *App) runSearch() {
	a.search.results = a.d.Search(a.search.query, a.search.terminal, a.plot.Cast())
	a.search.list = listState{}
}

func (a *App) keySearch(key, text string) {
	n := len(a.search.results)
	switch key {
	case "esc":
		a.overlay = overlayNone
	case "enter":
		if n == 0 {
			return
		}
		c := a.search.results[a.search.list.sel].Conflict
		a.overlay = overlayNone
		// An ending terminates the action, so it goes at the end of the plot.
		if a.search.terminal != 0 {
			a.addConflict(c, fmt.Sprintf("ending for C clause %d", a.search.terminal), true)
		} else {
			a.addConflict(c, "search", false)
		}
	case "up", "ctrl+p":
		a.search.list.move(-1, n)
	case "down", "ctrl+n":
		a.search.list.move(1, n)
	case "pgup":
		a.search.list.move(-5, n)
	case "pgdown":
		a.search.list.move(5, n)
	case "tab":
		if a.search.terminal != 0 {
			a.search.terminal = 0
		} else {
			a.search.terminal = a.plot.Masterplot.C
		}
		a.runSearch()
	case "backspace":
		a.search.query = dropLast(a.search.query)
		a.runSearch()
	case "ctrl+u":
		a.search.query = ""
		a.runSearch()
	default:
		if text != "" {
			a.search.query += text
			a.runSearch()
		}
	}
}

func dropLast(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return string(r[:len(r)-1])
}

// Draw paints the interface on a screen.
func (a *App) Draw(scr uv.Screen) {
	screen.Clear(scr)
	p := newPainter(scr)
	b := scr.Bounds()
	if b.Dx() < 60 || b.Dy() < 16 {
		p.text(b.Min.X, b.Min.Y, b.Dx(), "plotteau needs a terminal of 60 x 16 or larger", stError)
		return
	}
	switch a.screen {
	case screenMasterplot:
		a.drawMasterplot(p, b)
	case screenPicker:
		a.drawPicker(p, b)
	case screenExplore:
		a.drawExplore(p, b)
	}
	switch a.overlay {
	case overlayHelp:
		a.drawHelp(p, b)
	case overlaySearch:
		a.drawSearch(p, b)
	case overlayPrompt:
		a.drawPrompt(p, b)
	}
}
