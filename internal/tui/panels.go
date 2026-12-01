package tui

import (
	"fmt"
	"sort"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/chazu/plotteau/internal/plotto"
)

// panel is an overlay with keys and a drawing of its own.
type panel interface {
	key(a *App, key, text string)
	draw(a *App, p *painter, b uv.Rectangle)
}

// panelFooter draws the key hints on the last row of a panel. A status
// message takes the place of the hints.
func (a *App) panelFooter(p *painter, inner uv.Rectangle, hints ...string) {
	y := inner.Max.Y - 1
	if a.status != "" {
		st := stGood
		if a.statusErr {
			st = stError
		}
		p.text(inner.Min.X, y, inner.Dx(), a.status, st)
		return
	}
	p.keyHints(inner.Min.X, y, inner.Dx(), hints...)
}

// body returns the area of a panel above the footer.
func body(inner uv.Rectangle, top int) uv.Rectangle {
	return uv.Rect(inner.Min.X, inner.Min.Y+top, inner.Dx(), inner.Dy()-top-2)
}

// scrolled draws lines from a scroll position and keeps the position in
// range.
func (p *painter) scrolled(r uv.Rectangle, ls []line, scroll *int) {
	max := len(ls) - r.Dy()
	if max < 0 {
		max = 0
	}
	if *scroll > max {
		*scroll = max
	}
	if *scroll < 0 {
		*scroll = 0
	}
	p.lines(r, ls[*scroll:])
}

func beatList(beats []int) string {
	if len(beats) == 0 {
		return "not in the plot"
	}
	strs := make([]string, len(beats))
	for i, b := range beats {
		strs[i] = fmt.Sprint(b)
	}
	word := "beats "
	if len(beats) == 1 {
		word = "beat "
	}
	return word + strings.Join(strs, ", ")
}

// ---- The note of a beat ----

// notePanel is the editor for the writer's own version of a beat.
type notePanel struct {
	beat int
	ask  string
	in   textInput
}

// editNote opens the editor for the selected beat. A question goes above
// the text, and the answer starts a new paragraph of the note.
func (a *App) editNote(ask string) {
	e := a.current()
	if e == nil {
		a.fail("the plot is empty")
		return
	}
	text := e.Note
	if ask != "" && text != "" {
		text += "\n"
	}
	a.open(&notePanel{beat: a.lists[colPlot].sel, ask: ask, in: newInput(text)})
}

func (n *notePanel) key(a *App, key, text string) {
	switch key {
	case "esc":
		a.closeOverlay()
	case "enter":
		a.snapshot()
		a.plot.Entries[n.beat].Note = strings.TrimSpace(n.in.String())
		a.overlay, a.panel = overlayNone, nil
		a.say("note saved")
	case "ctrl+j", "alt+enter", "shift+enter":
		n.in.insert("\n")
	default:
		n.in.key(key, text)
	}
}

func (n *notePanel) paste(text string) {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	n.in.insert(strings.ReplaceAll(text, "\t", " "))
}

func (n *notePanel) draw(a *App, p *painter, b uv.Rectangle) {
	e := &a.plot.Entries[n.beat]
	h := b.Dy() - 4
	if h > 26 {
		h = 26
	}
	inner := a.modal(p, b, 100, h, fmt.Sprintf("Your version of beat %d", n.beat+1), e.Label())
	w := inner.Dx()
	ls := clip(wrap(append([]span{{"The book: ", stFaint}}, segSpans(a.View().Segments(e), stFaint)...), w), 4, w)
	ls = append(ls, line{})
	if n.ask != "" {
		ls = append(ls, wrap([]span{{"? ", stAccent}, {n.ask, stBold}}, w)...)
		ls = append(ls, line{})
	}
	y := inner.Min.Y + p.lines(uv.Rect(inner.Min.X, inner.Min.Y, w, inner.Dy()-2), ls)
	area := uv.Rect(inner.Min.X, y, w, inner.Max.Y-2-y)
	text := n.in.lines(stText, w)
	// Keep the line of the cursor in view.
	cur := 0
	for i, l := range text {
		for _, s := range l {
			if s.style.Attrs&uv.AttrReverse != 0 || s.text == "█" {
				cur = i
			}
		}
	}
	top := 0
	if cur >= area.Dy() {
		top = cur - area.Dy() + 1
	}
	p.lines(area, text[top:])
	a.panelFooter(p, inner, "enter", "save", "ctrl+j", "new paragraph", "esc", "cancel")
}

// ---- Questions ----

type questionPanel struct {
	beat int
	qs   []plotto.Question
	list listState
}

func (a *App) openQuestions() {
	if a.current() == nil {
		a.fail("the plot is empty")
		return
	}
	i := a.lists[colPlot].sel
	a.open(&questionPanel{beat: i, qs: a.View().Questions(a.plot, i)})
}

func (q *questionPanel) key(a *App, key, text string) {
	if moveKey(key, &q.list, len(q.qs)) {
		return
	}
	switch key {
	case "esc", "a":
		a.closeOverlay()
	case "enter", "i":
		if len(q.qs) > 0 {
			a.editNote(q.qs[q.list.sel].Text)
		}
	case "p":
		a.overlay, a.panel = overlayNone, nil
		a.openAssist()
	}
}

func (q *questionPanel) draw(a *App, p *painter, b uv.Rectangle) {
	e := &a.plot.Entries[q.beat]
	inner := a.modal(p, b, 100, b.Dy()-4, fmt.Sprintf("Questions about beat %d", q.beat+1), e.Label())
	w := inner.Dx()
	head := clip(wrap(segSpans(a.View().Segments(e), stFaint), w), 3, w)
	n := p.lines(inner, head)
	area := body(inner, n+1)
	rows := make([]row, len(q.qs))
	for i, qu := range q.qs {
		rows[i] = numbered(fmt.Sprintf("%-9s", qu.About), stFaint, []span{{qu.Text, stText}}, listWidth(area), 0)
		rows[i].gap = true
	}
	p.list(area, rows, &q.list, true)
	hints := []string{"↑↓", "select", "enter", "answer in your note"}
	if a.assistantOn() {
		hints = append(hints, "p", "ask Claude")
	}
	a.panelFooter(p, inner, append(hints, "esc", "close")...)
}

// ---- Cast ----

type castPanel struct {
	list listState
}

// castSymbols returns the characters of the plot, and then the cast members
// that are not in the plot.
func (a *App) castSymbols() []string {
	syms := a.plot.Cast()
	in := map[string]bool{}
	for _, s := range syms {
		in[s] = true
	}
	var rest []string
	for s := range a.proj.Cast {
		if !in[s] {
			rest = append(rest, s)
		}
	}
	sort.Strings(rest)
	return append(syms, rest...)
}

func (a *App) openCast() {
	if len(a.castSymbols()) == 0 {
		a.fail("the plot has no characters yet")
		return
	}
	a.open(&castPanel{})
}

func (c *castPanel) key(a *App, key, text string) {
	syms := a.castSymbols()
	if moveKey(key, &c.list, len(syms)) {
		return
	}
	if len(syms) == 0 {
		a.closeOverlay()
		return
	}
	c.list.clamp(len(syms))
	sym := syms[c.list.sel]
	switch key {
	case "esc", "C":
		a.closeOverlay()
	case "enter", "e":
		desc := ""
		if ch := a.d.Character(sym); ch != nil {
			desc = ", " + ch.Description
		}
		a.openPrompt(promptState{
			title: "Cast",
			label: "Name, pronouns (he, she, they), note   for " + sym + desc,
			in:    newInput(a.proj.Member(sym).String()),
			submit: func(input string) error {
				m := plotto.ParseMember(input)
				m.Secret = a.proj.Member(sym).Secret
				a.snapshot()
				a.proj.SetMember(sym, m)
				return nil
			},
		})
	case "x", "delete", "backspace":
		if !a.proj.Member(sym).Empty() {
			a.snapshot()
			a.proj.SetMember(sym, plotto.Member{})
		}
	case "N":
		a.opts.Names = !a.opts.Names
		a.saveOptions()
	case "U":
		a.openUnmask()
	case "v":
		a.openPOV(sym)
	}
}

func (c *castPanel) draw(a *App, p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 104, b.Dy()-4, "Cast", "")
	area := body(inner, 0)
	w := listWidth(area)
	v := a.View()
	syms := a.castSymbols()
	rows := make([]row, len(syms))
	for i, sym := range syms {
		m := a.proj.Member(sym)
		head := line{{fmt.Sprintf("%-6s", sym), stSymbol}}
		if m.Name != "" {
			head = append(head, span{m.Name, stBold})
		} else {
			head = append(head, span{"no name", stFaint})
		}
		if m.Pronouns != "" {
			head = append(head, span{" (" + m.Pronouns + ")", stText})
		}
		if ch := a.d.Character(sym); ch != nil {
			head = append(head, span{"  " + ch.Description, stFaint})
		}
		head = append(head, span{"  · " + beatList(a.plot.Beats(sym)), stFaint})
		r := row{lines: []line{head}, gap: true}
		if m.Note != "" {
			r.lines = append(r.lines, numbered("     ", stText, []span{{m.Note, stText}}, w, 0).lines...)
		}
		if m.Secret != "" {
			r.lines = append(r.lines, numbered("     ", stText, []span{{"in secret: ", stAccent}, {v.Describe(m.Secret), stText}}, w, 0).lines...)
		}
		rows[i] = r
	}
	p.list(area, rows, &c.list, true)
	names := "show symbols"
	if !a.opts.Names {
		names = "show names"
	}
	a.panelFooter(p, inner, "enter", "name", "x", "clear", "N", names, "U", "unmask", "v", "point of view", "esc", "close")
}

// ---- Unmask ----

type unmaskPanel struct {
	items []plotto.Unmask
	list  listState
}

func (a *App) openUnmask() {
	if len(a.plot.Entries) == 0 {
		a.fail("the plot is empty")
		return
	}
	a.open(&unmaskPanel{items: a.d.Unmasks(a.plot)})
}

func (u *unmaskPanel) key(a *App, key, text string) {
	if moveKey(key, &u.list, len(u.items)) {
		return
	}
	switch key {
	case "esc", "U":
		a.closeOverlay()
	case "enter", "space":
		if len(u.items) == 0 {
			return
		}
		it := u.items[u.list.sel]
		m := a.proj.Member(it.Mask)
		a.snapshot()
		if m.Secret == it.Face {
			m.Secret = ""
			a.say("%s is %s again", it.Mask, it.Mask)
		} else {
			m.Secret = it.Face
			a.say("%s is %s in secret: the cast and the questions now know it", it.Mask, it.Face)
		}
		a.proj.SetMember(it.Mask, m)
	}
}

func (u *unmaskPanel) draw(a *App, p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 104, b.Dy()-4, "Unmask: two characters are one person", fmt.Sprintf("%d ideas", len(u.items)))
	w := inner.Dx()
	n := p.lines(inner, wrap([]span{{"These characters have the same sex and are never in one beat. One of them can be the other in disguise.", stFaint}}, w))
	area := body(inner, n+1)
	if len(u.items) == 0 {
		p.lines(area, wrap([]span{{"No pair fits yet. The plot needs a stranger, a criminal, a mysterious person or some other character who can hide a second identity (A-4, A-5, A-8, AX).", stText}}, w))
		a.panelFooter(p, inner, "esc", "close")
		return
	}
	v := a.View()
	rows := make([]row, len(u.items))
	for i, it := range u.items {
		spans := []span{{"What if ", stText}, {v.Name(it.Mask), stSymbol}, {", " + role(a.d, it.Mask) + ", is ", stText},
			{v.Name(it.Face), stSymbol}, {", " + role(a.d, it.Face) + "?", stText}}
		if a.proj.Member(it.Mask).Secret == it.Face {
			spans = append(spans, span{" ✓", stGood})
		}
		ls := wrap(spans, listWidth(area))
		where := it.Mask + ": " + beatList(it.MaskBeats) + " · " + it.Face + ": " + beatList(it.FaceBeats)
		ls = append(ls, line{{where, stFaint}})
		rows[i] = row{lines: ls, gap: true}
	}
	p.list(area, rows, &u.list, true)
	a.panelFooter(p, inner, "↑↓", "select", "enter", "keep or drop this twist", "esc", "close")
}

// role returns the description of a character in the book.
func role(d *plotto.Dataset, sym string) string {
	if ch := d.Character(sym); ch != nil {
		return "the " + strings.TrimPrefix(strings.TrimPrefix(ch.Description, "a "), "an ")
	}
	return "a character"
}

// ---- Point of view ----

type povPanel struct {
	syms   []string
	list   listState
	whole  bool
	scroll int
}

// openPOV shows the plot from the side of one character.
func (a *App) openPOV(sym string) {
	pv := &povPanel{}
	for _, s := range a.plot.Cast() {
		if ch := a.d.Character(s); ch != nil && ch.Sex != "none" {
			if s == sym {
				pv.list.sel = len(pv.syms)
			}
			pv.syms = append(pv.syms, s)
		}
	}
	if len(pv.syms) == 0 {
		a.fail("the plot has no characters yet")
		return
	}
	a.open(pv)
}

func (pv *povPanel) key(a *App, key, text string) {
	sym := pv.syms[pv.list.sel]
	switch key {
	case "up", "k", "down", "j", "home", "g", "end", "G":
		moveKey(key, &pv.list, len(pv.syms))
		pv.scroll = 0
	case "pgup":
		pv.scroll -= 5
	case "pgdown":
		pv.scroll += 5
	case "tab":
		pv.whole, pv.scroll = !pv.whole, 0
	case "esc", "v":
		a.closeOverlay()
	case "enter", "s":
		name := a.View().Name(sym)
		a.openSearch(searchState{
			subst:  a.d.PointOfView(sym),
			origin: "subplot of " + sym,
			title:  "A Conflict with " + name + " as the protagonist",
		})
	}
}

// thread writes the beats of one character, and a question for each part
// of the plot that happens without the character.
func (pv *povPanel) thread(a *App, sym string, w int) []line {
	v := a.View()
	name, pr := v.Name(sym), v.Pronoun(sym)
	ls := wrap([]span{{"The plot as ", stText}, {v.Describe(sym), stAccent}, {" lives it", stText}}, w)
	ls = append(ls, line{})
	n := len(a.plot.Entries)
	gap := func(from, to int) {
		if from > to {
			return
		}
		beats := fmt.Sprintf("Beat %d happens", from)
		if to > from {
			beats = fmt.Sprintf("Beats %d to %d happen", from, to)
		}
		var q string
		switch {
		case from == 1:
			q = fmt.Sprintf("%s before %s comes into the plot. What does %s do in this time?", beats, name, pr.Subj)
		case to == n:
			q = fmt.Sprintf("%s after the last beat of %s. What becomes of %s?", beats, name, pr.Obj)
		default:
			q = fmt.Sprintf("%s without %s. Where is %s, and how much of this does %s know?", beats, name, pr.Subj, pr.Subj)
		}
		ls = append(ls, wrap([]span{{"? ", stAccent}, {q, stFaint}}, w)...)
		ls = append(ls, line{})
	}
	start := 1
	for _, bt := range a.plot.Beats(sym) {
		gap(start, bt-1)
		e := &a.plot.Entries[bt-1]
		ls = append(ls, numbered(fmt.Sprintf("%d.", bt), stID, segSpans(v.Segments(e), stText), w, 0).lines...)
		if e.Note != "" {
			ls = append(ls, wrapText("✎ "+e.Note, stGood, w)...)
		}
		ls = append(ls, line{})
		start = bt + 1
	}
	gap(start, n)
	return ls
}

// transposed writes the whole plot with the character in the place of the
// protagonist. It shows the symbols, because the roles are the point.
func (pv *povPanel) transposed(a *App, sym string, w int) []line {
	pov := a.d.PointOfView(sym)
	hero := a.d.Protagonist(sym)
	head := "The whole plot with " + sym + " as " + hero + ", and " + hero + " as " + sym
	if sym == "B" {
		head = "The whole plot with B as A, and A as B"
	}
	if len(pov) == 0 {
		head = "The whole plot: A is the protagonist of the book"
	}
	ls := wrap([]span{{head, stAccent}}, w)
	ls = append(ls, line{})
	// The cast is not in this view: a name and its pronouns belong to a
	// person, and here the symbols stand for the roles.
	v := plotto.View{D: a.d, Pronouns: a.opts.Pronouns}
	for i := range a.plot.Entries {
		e := a.plot.Entries[i]
		e.Subst = e.Subst.Then(pov)
		ls = append(ls, numbered(fmt.Sprintf("%d.", i+1), stID, segSpans(v.Segments(&e), stText), w, 0).lines...)
		ls = append(ls, line{})
	}
	return ls
}

func (pv *povPanel) draw(a *App, p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 124, b.Dy()-2, "Point of view", "")
	area := body(inner, 0)
	wL := 30
	if area.Dx() < 90 {
		wL = 22
	}
	left := uv.Rect(area.Min.X, area.Min.Y, wL, area.Dy())
	right := uv.Rect(area.Min.X+wL+2, area.Min.Y, area.Dx()-wL-2, area.Dy())
	v := a.View()
	rows := make([]row, len(pv.syms))
	for i, s := range pv.syms {
		ls := []line{{{v.Name(s), stSymbol}}}
		if ch := a.d.Character(s); ch != nil {
			ls = append(ls, wrap([]span{{ch.Description, stFaint}}, listWidth(left))...)
		}
		ls = append(ls, line{{beatList(a.plot.Beats(s)), stFaint}})
		rows[i] = row{lines: ls, gap: true}
	}
	p.list(left, rows, &pv.list, true)
	sym := pv.syms[pv.list.sel]
	var ls []line
	other := "whole plot, roles exchanged"
	if pv.whole {
		ls = pv.transposed(a, sym, right.Dx())
		other = "the beats of this character"
	} else {
		ls = pv.thread(a, sym, right.Dx())
	}
	p.scrolled(right, ls, &pv.scroll)
	a.panelFooter(p, inner, "↑↓", "character", "tab", other, "enter", "find a subplot for "+v.Name(sym), "pgdn", "scroll", "esc", "close")
}

// ---- Setting ----

type settingPanel struct {
	row int
}

func (s *settingPanel) key(a *App, key, text string) {
	n := len(plotto.SettingFields)
	switch key {
	case "up", "k":
		s.row = (s.row + n - 1) % n
	case "down", "j":
		s.row = (s.row + 1) % n
	case "esc", "t":
		a.closeOverlay()
	case "r":
		a.snapshot()
		a.proj.Setting = plotto.DealSetting(a.rng)
	case "enter", "space":
		a.snapshot()
		if a.proj.Setting.Empty() {
			a.proj.Setting = plotto.DealSetting(a.rng)
		} else {
			a.proj.Setting.Redeal(a.rng, s.row)
		}
	case "e":
		row := s.row
		a.openPrompt(promptState{
			title: "Setting",
			label: plotto.SettingFields[row] + " in your own words",
			in:    newInput(a.proj.Setting.Field(row)),
			submit: func(input string) error {
				a.snapshot()
				a.proj.Setting.SetField(row, strings.TrimSpace(input))
				return nil
			},
		})
	case "x", "delete", "backspace":
		if !a.proj.Setting.Empty() {
			a.snapshot()
			a.proj.Setting = plotto.Setting{}
		}
	}
}

func (s *settingPanel) draw(a *App, p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 92, 16, "Setting card", "")
	w := inner.Dx()
	n := p.lines(inner, wrap([]span{{"The situations of the book are of 1928. A card gives the plot a different time, place and trade, so that you must translate each situation.", stFaint}}, w))
	y := inner.Min.Y + n + 1
	hint := []string{"The time of the story", "Where it happens", "The trade of the protagonist", "A rule for the telling"}
	for i, f := range plotto.SettingFields {
		mark, st := "  ", stFaint
		if i == s.row {
			mark, st = "▌ ", stAccent
		}
		p.text(inner.Min.X, y, 2, mark, stAccent)
		p.text(inner.Min.X+2, y, 9, f, st)
		val := a.proj.Setting.Field(i)
		if val == "" {
			p.text(inner.Min.X+12, y, w-12, hint[i], stFaint)
			y++
		} else {
			ls := wrap([]span{{val, stBold}}, w-12)
			y += p.lines(uv.Rect(inner.Min.X+12, y, w-12, 2), ls)
		}
	}
	a.panelFooter(p, inner, "r", "deal a card", "enter", "deal this line again", "e", "write it", "x", "clear", "esc", "close")
}

// ---- Branches ----

type branchPanel struct {
	list listState
}

// fork copies the plot to a new branch and goes to the copy.
func (a *App) fork() {
	if len(a.plot.Entries) == 0 {
		a.fail("the plot is empty")
		return
	}
	a.snapshot()
	c := a.proj.Fork()
	a.plot = c
	a.say("this is %s, a copy of the plot: [ and ] go from branch to branch", c.Name)
}

// switchBranch shows branch i. The number wraps at both ends.
func (a *App) switchBranch(i int) {
	n := len(a.proj.Plots)
	if n < 2 {
		a.fail("the plot has one branch: f makes a second one")
		return
	}
	a.proj.Active = (i + n) % n
	a.plot = a.proj.Plot()
	a.setMasterplot(a.plot.Masterplot)
	a.selectEntry(a.lists[colPlot].sel)
	a.dirty = true
	a.say("branch %d of %d: %s", a.proj.Active+1, n, a.plot.Name)
}

func (bp *branchPanel) key(a *App, key, text string) {
	n := len(a.proj.Plots)
	if moveKey(key, &bp.list, n) {
		return
	}
	bp.list.clamp(n)
	i := bp.list.sel
	switch key {
	case "esc", "B":
		a.closeOverlay()
	case "enter":
		if i != a.proj.Active {
			a.switchBranch(i)
		}
		a.closeOverlay()
	case "f":
		a.fork()
		bp.list.sel = a.proj.Active
	case "n", "e":
		a.openPrompt(promptState{
			title: "Branch",
			label: "The name of the branch",
			in:    newInput(a.proj.Plots[i].Name),
			submit: func(input string) error {
				name := strings.TrimSpace(input)
				if name == "" {
					return fmt.Errorf("a branch needs a name")
				}
				a.snapshot()
				a.proj.Plots[i].Name = name
				return nil
			},
		})
	case "x", "delete", "backspace":
		if n < 2 {
			a.fail("a project keeps one branch")
			return
		}
		a.snapshot()
		a.proj.DropBranch(i)
		a.plot = a.proj.Plot()
		a.setMasterplot(a.plot.Masterplot)
		a.selectEntry(a.lists[colPlot].sel)
		bp.list.clamp(len(a.proj.Plots))
		a.say("removed the branch (u to undo)")
	}
}

func (bp *branchPanel) draw(a *App, p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 104, b.Dy()-4, "Branches", fmt.Sprintf("%d", len(a.proj.Plots)))
	w := inner.Dx()
	n := p.lines(inner, wrap([]span{{"A branch is a copy of the plot that you can change with no effect on the others. Use branches to try two or three alternatives.", stFaint}}, w))
	area := body(inner, n+1)
	rows := make([]row, len(a.proj.Plots))
	for i, pl := range a.proj.Plots {
		head := line{{"  ", stText}, {pl.Name, stBold}}
		if i == a.proj.Active {
			head = line{{"● ", stGood}, {pl.Name, stBold}, {"  on screen", stGood}}
		}
		head = append(head, span{fmt.Sprintf("  %d Conflicts", len(pl.Entries)), stFaint})
		shared := a.proj.Shared(i)
		if i != a.proj.Active {
			head = append(head, span{fmt.Sprintf(" · the same up to beat %d", shared), stFaint})
		} else {
			shared = 0
		}
		var ids []span
		for j := shared; j < len(pl.Entries); j++ {
			if len(ids) > 0 {
				ids = append(ids, span{" → ", stFaint})
			}
			ids = append(ids, span{pl.Entries[j].Conflict.ID, stID})
		}
		ls := []line{head}
		if len(ids) > 0 {
			lead := "  "
			if shared > 0 {
				lead = "  then "
			}
			ls = append(ls, clip(wrap(append([]span{{lead, stFaint}}, ids...), listWidth(area)), 2, listWidth(area))...)
		}
		rows[i] = row{lines: ls, gap: true}
	}
	p.list(area, rows, &bp.list, true)
	a.panelFooter(p, inner, "enter", "go to branch", "f", "fork", "n", "name", "x", "remove", "esc", "close")
}

// ---- Options ----

type optionsPanel struct {
	list listState
}

func (o *optionsPanel) key(a *App, key, text string) {
	if moveKey(key, &o.list, len(optionList)) {
		return
	}
	switch key {
	case "esc", "O":
		a.closeOverlay()
	case "enter", "space":
		v := optionList[o.list.sel].get(&a.opts)
		*v = !*v
		a.saveOptions()
		// The lists of the columns can have a different length now.
		a.lists[colLeadUps], a.lists[colCarryOns] = listState{}, listState{}
	}
}

func (o *optionsPanel) draw(a *App, p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 96, b.Dy()-4, "Options", "")
	w := inner.Dx()
	n := p.lines(inner, wrap([]span{{"Each option is an addition of plotteau to the method of the book. With all options off, plotteau shows only what the book gives.", stFaint}}, w))
	area := body(inner, n+1)
	rows := make([]row, len(optionList))
	for i, opt := range optionList {
		mark, st := "[ ] ", stFaint
		if *opt.get(&a.opts) {
			mark, st = "[x] ", stGood
		}
		ls := []line{{{mark, st}, {opt.name, stBold}}}
		ls = append(ls, wrap([]span{{"    " + opt.desc, stFaint}}, listWidth(area))...)
		rows[i] = row{lines: ls, gap: true}
	}
	p.list(area, rows, &o.list, true)
	a.panelFooter(p, inner, "↑↓", "select", "space", "turn on or off", "esc", "close")
}

// ---- Quit ----

type quitPanel struct{}

func (quitPanel) key(a *App, key, text string) {
	switch key {
	case "s", "enter":
		if a.save() {
			a.quit = true
		}
	case "q", "y":
		a.quit = true
	case "esc", "n":
		a.closeOverlay()
	}
}

func (quitPanel) draw(a *App, p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 66, 6, "Quit", "")
	p.lines(inner, wrap([]span{{"The project has changes that are not in a file.", stText}}, inner.Dx()))
	a.panelFooter(p, inner, "s", "save and quit", "q", "quit, do not save", "esc", "go back")
}
