// Package tui is the terminal interface of plotteau. It draws with
// ultraviolet.
package tui

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/ultraviolet/screen"

	"github.com/chazu/plotteau/internal/llm"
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
	// overlayPanel shows the panel in App.panel.
	overlayPanel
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

	// The project, and its active branch.
	proj  *plotto.Project
	plot  *plotto.Plot
	undo  []*plotto.Project
	path  string
	dirty bool
	opts  Options

	// Explore screen.
	col   int
	lists [3]listState

	search     searchState
	prompt     promptState
	panel      panel
	helpScroll int

	status    string
	statusErr bool

	// Background work, for the assistant.
	async  chan func()
	busy   int
	spin   int
	Inline bool // run background work in HandleKey, for tests

	// Assistant answers the requests of the "p" key. Nil turns it off.
	Assistant llm.Assistant
	// SaveDir is the directory for saved projects and plots.
	SaveDir string
	// OptionsPath is the file that keeps the options. Empty keeps none.
	OptionsPath string
	// Now returns the time for the name of a saved plot.
	Now func() time.Time
}

type searchState struct {
	query    string
	terminal int
	results  []plotto.Match
	list     listState

	// similar shows the Conflicts most like this one while the query is empty.
	similar *plotto.Conflict
	// subst applies to each result. It puts a character in the place of the
	// protagonist for a subplot.
	subst  plotto.Subst
	origin string
	title  string
	// onPick takes the chosen Conflict. Nil adds it to the plot.
	onPick func(c *plotto.Conflict)
}

type promptState struct {
	title  string
	label  string
	in     textInput
	submit func(string) error
}

// New makes an App that starts on the Masterplot screen with a random
// Masterplot.
func New(d *plotto.Dataset, rng *rand.Rand) *App {
	a := &App{d: d, rng: rng, col: colPlot, Now: time.Now, opts: DefaultOptions(), async: make(chan func(), 16)}
	a.proj = plotto.NewProject()
	a.plot = a.proj.Plot()
	a.setMasterplot(plotto.RandomMasterplot(d, rng))
	return a
}

// Open shows a project. The path is the file that "s" writes.
func (a *App) Open(p *plotto.Project, path string) {
	a.proj, a.plot, a.path = p, p.Plot(), path
	a.undo, a.dirty = nil, false
	if len(a.plot.Entries) > 0 || a.plot.Masterplot != (plotto.Masterplot{}) {
		a.setMasterplot(a.plot.Masterplot)
	} else {
		a.plot.Masterplot = a.masterplot()
	}
	if len(a.plot.Entries) > 0 {
		a.screen = screenExplore
		a.selectEntry(0)
	}
}

// Plot returns the current plot.
func (a *App) Plot() *plotto.Plot { return a.plot }

// Project returns the current project.
func (a *App) Project() *plotto.Project { return a.proj }

// Done reports whether the user asked to quit.
func (a *App) Done() bool { return a.quit }

// View returns the view of the project with the options of the user.
func (a *App) View() plotto.View {
	return plotto.View{D: a.d, Cast: a.proj.Cast, Names: a.opts.Names, Pronouns: a.opts.Pronouns}
}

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
	case overlayPanel:
		a.panel.key(a, key, k.Text)
		return
	}
	switch key {
	case "q":
		a.requestQuit()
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
	switch a.overlay {
	case overlaySearch:
		a.search.query += strings.Join(strings.Fields(text), " ")
		a.runSearch()
	case overlayPrompt:
		a.prompt.in.insert(strings.Join(strings.Fields(text), " "))
	case overlayPanel:
		if p, ok := a.panel.(interface{ paste(text string) }); ok {
			p.paste(text)
		}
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

// chooseMasterplot stores the Masterplot of the lists in the plot.
func (a *App) chooseMasterplot() {
	m := a.masterplot()
	if m != a.plot.Masterplot && len(a.plot.Entries) > 0 {
		a.dirty = true
	}
	a.plot.Masterplot = m
}

func (a *App) keyMasterplot(key string) {
	if moveKey(key, &a.mpLists[a.mpCol], a.mpCount(a.mpCol)) {
		a.chooseMasterplot()
		return
	}
	switch key {
	case "left", "h", "shift+tab":
		a.mpCol = (a.mpCol + 2) % 3
	case "right", "l", "tab":
		a.mpCol = (a.mpCol + 1) % 3
	case "r":
		a.mpLists[a.mpCol].sel = a.rng.IntN(a.mpCount(a.mpCol))
		a.chooseMasterplot()
	case "R":
		a.setMasterplot(plotto.RandomMasterplot(a.d, a.rng))
	case "enter":
		a.chooseMasterplot()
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
		a.openSearch(searchState{})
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
	a.addEntry(plotto.NewEntry(c, origin), atEnd)
}

func (a *App) addEntry(e plotto.Entry, atEnd bool) {
	a.snapshot()
	at := 0
	if len(a.plot.Entries) > 0 {
		at = a.lists[colPlot].sel + 1
	}
	if atEnd {
		at = len(a.plot.Entries)
	}
	a.plot.Insert(at, e)
	a.selectEntry(at)
	a.screen, a.col = screenExplore, colPlot
	a.say("added %s", e.Label())
}

// ---- Explore screen ----

// snapshot keeps the project for undo. Call it before each change.
func (a *App) snapshot() {
	a.undo = append(a.undo, a.proj.Clone())
	if len(a.undo) > 200 {
		a.undo = a.undo[1:]
	}
	a.dirty = true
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

// steps returns the moves from the selected entry for a column: the
// suggestions of the book and, with the option, the reverse links.
func (a *App) steps(col int) []plotto.Step {
	e := a.current()
	if e == nil {
		return nil
	}
	if col == colLeadUps {
		return a.d.Steps(e, plotto.LeadUp, a.opts.Reverse)
	}
	return a.d.Steps(e, plotto.CarryOn, a.opts.Reverse)
}

func (a *App) colCount(col int) int {
	if col == colPlot {
		return len(a.plot.Entries)
	}
	return len(a.steps(col))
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
		a.openSearch(searchState{terminal: a.plot.Masterplot.C})
	case "/":
		a.openSearch(searchState{})
	case "n":
		a.openPicker()
	case "m", "esc":
		a.screen = screenMasterplot
	case "u":
		a.undoLast()
	case "s":
		a.save()
	case "w":
		a.export()

	// The notebook.
	case "i":
		a.editNote("")
	case "a":
		a.openQuestions()
	case "C":
		a.openCast()
	case "T":
		a.openTitlePrompt()
	case "t":
		a.open(&settingPanel{})
	case "f":
		a.fork()
	case "[":
		a.switchBranch(a.proj.Active - 1)
	case "]":
		a.switchBranch(a.proj.Active + 1)
	case "B":
		a.open(&branchPanel{list: listState{sel: a.proj.Active}})

	// The ideas.
	case "U":
		a.openUnmask()
	case "v":
		a.openPOV("")
	case "b":
		a.openBridge()
	case "L":
		if e := a.current(); e != nil {
			a.openSearch(searchState{similar: e.Conflict, title: "Conflicts like " + e.Conflict.ID})
		} else {
			a.fail("the plot is empty")
		}
	case "p":
		a.openAssist()
	case "O":
		a.open(&optionsPanel{})
	}
}

// follow adds the step at index i of a column to the plot. A lead-up goes
// before the selected entry. A carry-on goes after it. The selection moves
// to the new entry, so that the user can continue along the chain.
func (a *App) follow(col, i int) {
	parent := a.current()
	steps := a.steps(col)
	if parent == nil || i < 0 || i >= len(steps) {
		a.fail("no suggestion to add")
		return
	}
	s := steps[i]
	origin := "carry-on of " + parent.Conflict.ID
	if col == colLeadUps {
		origin = "lead-up of " + parent.Conflict.ID
	}
	if s.Reverse {
		origin = "reverse " + origin
	}
	entries := a.d.Take(parent, s, origin)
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
	active, branches := a.proj.Active, len(a.proj.Plots)
	a.proj = a.undo[len(a.undo)-1]
	a.undo = a.undo[:len(a.undo)-1]
	a.plot = a.proj.Plot()
	if a.proj.Active == active && len(a.proj.Plots) == branches {
		// A change of the Masterplot is not a step that undo takes back.
		a.plot.Masterplot = a.masterplot()
	} else {
		// A different branch is on screen now, with its own Masterplot.
		a.setMasterplot(a.plot.Masterplot)
	}
	a.selectEntry(a.lists[colPlot].sel)
	a.dirty = true
	a.say("undone")
}

// baseName returns the path of the project file with no extension. A
// project with no file gets a name from the clock.
func (a *App) baseName() string {
	if a.path != "" {
		return strings.TrimSuffix(a.path, filepath.Ext(a.path))
	}
	name := "plot-" + a.Now().Format("20060102-150405")
	if a.SaveDir != "" {
		return filepath.Join(a.SaveDir, name)
	}
	return name
}

// save writes the project file. The file holds all branches, the notes,
// the cast and the setting, and plotteau can open it again.
func (a *App) save() bool {
	if len(a.plot.Entries) == 0 {
		a.fail("the plot is empty")
		return false
	}
	path := a.path
	if path == "" {
		path = a.baseName() + ".json"
	}
	var b strings.Builder
	if err := a.proj.Save(&b); err != nil {
		a.fail("save failed: %v", err)
		return false
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		a.fail("save failed: %v", err)
		return false
	}
	a.path, a.dirty = path, false
	a.say("saved %s (open it again with: plotteau %s)", path, path)
	return true
}

// export writes the active branch as a Markdown file.
func (a *App) export() {
	if len(a.plot.Entries) == 0 {
		a.fail("the plot is empty")
		return
	}
	path := a.baseName() + ".md"
	if err := os.WriteFile(path, []byte(a.proj.Markdown(a.d, a.View())), 0o644); err != nil {
		a.fail("write failed: %v", err)
		return
	}
	a.say("wrote %s", path)
}

func (a *App) openChangePrompt() {
	e := a.current()
	if e == nil {
		a.fail("the plot is empty")
		return
	}
	a.openPrompt(promptState{
		title: "Change",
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
	})
}

func (a *App) openTitlePrompt() {
	a.openPrompt(promptState{
		title: "Title",
		label: "The title of the story",
		in:    newInput(a.proj.Title),
		submit: func(input string) error {
			a.snapshot()
			a.proj.Title = strings.TrimSpace(input)
			return nil
		},
	})
}

// ---- Overlays ----

// open shows a panel over the screen.
func (a *App) open(p panel) {
	a.panel, a.overlay = p, overlayPanel
}

// closeOverlay closes the overlay on top. A search or a prompt that a panel
// opened goes back to the panel.
func (a *App) closeOverlay() {
	if a.overlay != overlayPanel && a.panel != nil {
		a.overlay = overlayPanel
		return
	}
	a.overlay, a.panel = overlayNone, nil
}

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

func (a *App) openPrompt(p promptState) {
	if a.overlay != overlayPanel {
		a.panel = nil
	}
	a.prompt, a.overlay = p, overlayPrompt
}

func (a *App) keyPrompt(key, text string) {
	switch key {
	case "esc":
		a.closeOverlay()
	case "enter":
		if err := a.prompt.submit(a.prompt.in.String()); err != nil {
			a.fail("%v", err)
			return
		}
		a.closeOverlay()
	default:
		a.prompt.in.key(key, text)
	}
}

func (a *App) openSearch(s searchState) {
	if a.overlay != overlayPanel {
		a.panel = nil
	}
	a.search = s
	a.runSearch()
	a.overlay = overlaySearch
}

func (a *App) runSearch() {
	s := &a.search
	s.list = listState{}
	if s.similar != nil && s.query == "" {
		s.results = a.d.Similar(s.similar, 40)
		return
	}
	cast := a.plot.Cast()
	if len(s.subst) > 0 {
		// A result gets the changes of the search. The change is a
		// transposition, so the cast with the same change tells which
		// symbols of the result are characters of the plot.
		for i, sym := range cast {
			cast[i] = s.subst.Lookup(sym)
		}
	}
	s.results = a.d.Search(s.query, s.terminal, cast)
}

func (a *App) keySearch(key, text string) {
	s := &a.search
	n := len(s.results)
	switch key {
	case "esc":
		a.closeOverlay()
	case "enter":
		if n == 0 {
			return
		}
		c := s.results[s.list.sel].Conflict
		if s.onPick != nil {
			a.closeOverlay()
			s.onPick(c)
			return
		}
		a.overlay, a.panel = overlayNone, nil
		e := plotto.NewEntry(c, "search")
		e.Subst = s.subst
		switch {
		case s.terminal != 0:
			// An ending terminates the action, so it goes at the end of the plot.
			e.Origin = fmt.Sprintf("ending for C clause %d", s.terminal)
		case s.origin != "":
			e.Origin = s.origin
		case s.similar != nil && s.query == "":
			e.Origin = "like " + s.similar.ID
		}
		a.addEntry(e, s.terminal != 0)
	case "up", "ctrl+p":
		s.list.move(-1, n)
	case "down", "ctrl+n":
		s.list.move(1, n)
	case "pgup":
		s.list.move(-5, n)
	case "pgdown":
		s.list.move(5, n)
	case "tab":
		if s.terminal != 0 {
			s.terminal = 0
		} else {
			s.terminal = a.plot.Masterplot.C
		}
		a.runSearch()
	case "backspace":
		s.query = dropLast(s.query)
		a.runSearch()
	case "ctrl+u":
		s.query = ""
		a.runSearch()
	default:
		if text != "" {
			s.query += text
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

// requestQuit quits, or asks first when the project has changes that are
// not in a file.
func (a *App) requestQuit() {
	if a.dirty && len(a.plot.Entries) > 0 && a.hasWork() {
		a.open(&quitPanel{})
		return
	}
	a.quit = true
}

// hasWork reports whether the project holds work that the outline, which
// plotteau prints when it quits, does not keep in full: a note, a second
// branch, a cast, a setting, a synopsis or a file of its own.
func (a *App) hasWork() bool {
	p := a.proj
	for _, pl := range p.Plots {
		for i := range pl.Entries {
			if pl.Entries[i].Note != "" {
				return true
			}
		}
	}
	return a.path != "" || len(p.Plots) > 1 || len(p.Cast) > 0 || !p.Setting.Empty() || p.Synopsis != "" || p.Title != ""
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
	case overlayPanel:
		a.panel.draw(a, p, b)
	}
}
