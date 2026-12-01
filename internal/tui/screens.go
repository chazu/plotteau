package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/ultraviolet/screen"
	"github.com/charmbracelet/x/ansi"

	"github.com/chazu/plotteau/internal/plotto"
)

// numbered makes a list row with a number column and wrapped text.
func numbered(num string, numStyle uv.Style, spans []span, width, maxLines int) row {
	indent := ansi.StringWidth(num) + 1
	ls := wrap(spans, width-indent)
	if maxLines > 0 {
		ls = clip(ls, maxLines, width-indent)
	}
	if len(ls) == 0 {
		ls = []line{{}}
	}
	out := make([]line, len(ls))
	for i, l := range ls {
		if i == 0 {
			out[i] = append(line{{num + " ", numStyle}}, l...)
		} else {
			out[i] = append(line{{strings.Repeat(" ", indent), stText}}, l...)
		}
	}
	return row{lines: out}
}

// badges returns the terminal marks of a Conflict. A mark tells which
// C Clause the Conflict can terminate. The mark of the C Clause of the
// Masterplot is in reverse video.
func (a *App) badges(c *plotto.Conflict) []span {
	var out []span
	for _, n := range c.Terminal {
		st := stGood
		if n == a.plot.Masterplot.C {
			st = stGoodHot
		}
		out = append(out, span{" ", stText}, span{fmt.Sprintf("C%d", n), st})
	}
	return out
}

// distance returns a mark with the number of steps from a Conflict to an
// ending of the C Clause, for example ⇢2. A terminal Conflict of the
// C Clause has its own mark and gets none.
func (a *App) distance(c *plotto.Conflict) []span {
	if !a.opts.Distance || c.IsTerminalFor(a.plot.Masterplot.C) {
		return nil
	}
	n, ok := a.d.Graph(a.opts.Reverse).ToEnding(a.plot.Masterplot.C, c.ID)
	if !ok {
		return nil
	}
	return []span{{" ", stText}, {fmt.Sprintf("⇢%d", n), stGood}}
}

// themeStyle gives each group of the book a color.
func themeStyle(c *plotto.Conflict) uv.Style {
	switch c.Group {
	case "Love and Courtship":
		return uv.Style{Fg: ansi.Magenta}
	case "Married Life":
		return uv.Style{Fg: ansi.Blue}
	}
	return uv.Style{Fg: ansi.Yellow}
}

// conflictRow makes a list row for a Conflict: a head line and a preview of
// the text.
func (a *App) conflictRow(e *plotto.Entry, head line, width, maxLines int) row {
	head = append(head, a.badges(e.Conflict)...)
	ls := wrap(segSpans(a.View().Segments(e), stText), width)
	if maxLines > 0 {
		ls = clip(ls, maxLines, width)
	}
	return row{lines: append([]line{head}, ls...)}
}

// masterplotLines writes the Masterplot on three lines, as the book does.
func (a *App) masterplotLines() []line {
	m := a.plot.Masterplot
	ac, bc, cc := a.d.AClause(m.A), a.d.BClause(m.B), a.d.CClause(m.C)
	trim := func(s string) string { return strings.TrimRight(strings.TrimSpace(s), ".,") }
	lower := func(s string) string {
		if s == "" {
			return s
		}
		return strings.ToLower(s[:1]) + s[1:]
	}
	return []line{
		{{fmt.Sprintf("A %2d  ", ac.Number), stID}, {trim(ac.Text) + ",", stText}},
		{{fmt.Sprintf("B %2d  ", bc.Number), stID}, {lower(trim(bc.Text)) + ",", stText}},
		{{fmt.Sprintf("C %2d  ", cc.Number), stID}, {lower(trim(cc.Text)) + ".", stText}},
	}
}

func (a *App) footer(p *painter, b uv.Rectangle, hints ...string) {
	y := b.Max.Y - 1
	if a.status != "" {
		st := stGood
		if a.statusErr {
			st = stError
		}
		p.text(b.Min.X+1, y, b.Dx()-2, a.status, st)
		return
	}
	p.keyHints(b.Min.X+1, y, b.Dx()-2, hints...)
}

func (a *App) titleBar(p *painter, b uv.Rectangle, text string) {
	used := p.text(b.Min.X+1, b.Min.Y, b.Dx()-2, "plotteau", stAccent)
	p.text(b.Min.X+1+used+2, b.Min.Y, b.Dx()-used-4, text, stFaint)
}

// projectLine names the project: the title or the file, a mark for changes
// that are not saved, and the branch.
func (a *App) projectLine() string {
	var parts []string
	name := a.proj.Title
	if name == "" && a.path != "" {
		name = filepath.Base(a.path)
	}
	if name != "" {
		if a.dirty {
			name += " ●"
		}
		parts = append(parts, name)
	}
	if n := len(a.proj.Plots); n > 1 {
		parts = append(parts, fmt.Sprintf("branch %d/%d “%s”", a.proj.Active+1, n, a.plot.Name))
	}
	return strings.Join(parts, " · ")
}

// ---- Masterplot screen ----

func (a *App) drawMasterplot(p *painter, b uv.Rectangle) {
	a.titleBar(p, b, "Choose a Masterplot: a protagonist (A), an action (B) and an ending (C)")

	const bottomH = 6
	top := uv.Rect(b.Min.X, b.Min.Y+1, b.Dx(), b.Dy()-2-bottomH)
	wA := top.Dx() * 26 / 100
	wC := top.Dx() * 30 / 100
	wB := top.Dx() - wA - wC
	rects := [3]uv.Rectangle{
		uv.Rect(top.Min.X, top.Min.Y, wA, top.Dy()),
		uv.Rect(top.Min.X+wA, top.Min.Y, wB, top.Dy()),
		uv.Rect(top.Min.X+wA+wB, top.Min.Y, wC, top.Dy()),
	}
	titles := [3]string{"A Clause", "B Clause", "C Clause"}

	for col := 0; col < 3; col++ {
		note := fmt.Sprintf("%d/%d", a.mpLists[col].sel+1, a.mpCount(col))
		inner := p.panel(rects[col], titles[col], note, a.mpCol == col)
		w := listWidth(inner)
		var rows []row
		switch col {
		case 0:
			for _, c := range a.d.AClauses {
				rows = append(rows, numbered(fmt.Sprintf("%2d", c.Number), stFaint, []span{{c.Text, stText}}, w, 0))
			}
		case 1:
			for _, c := range a.d.BClauses {
				rows = append(rows, numbered(fmt.Sprintf("%2d", c.Number), stFaint, []span{{c.Text, stText}}, w, 0))
			}
		case 2:
			for _, c := range a.d.CClauses {
				rows = append(rows, numbered(fmt.Sprintf("%2d", c.Number), stFaint, []span{{c.Text, stText}}, w, 0))
			}
		}
		p.list(inner, rows, &a.mpLists[col], a.mpCol == col)
	}

	bottom := uv.Rect(b.Min.X, top.Max.Y, b.Dx(), bottomH)
	inner := p.panel(bottom, "Masterplot", "", false)
	ls := a.masterplotLines()
	n := len(a.d.ConflictsFor(a.plot.Masterplot.B))
	ls = append(ls, line{{fmt.Sprintf("%d Conflicts exemplify this B Clause.", n), stFaint}})
	p.lines(inner, ls)

	next := "choose a Conflict"
	if len(a.plot.Entries) > 0 {
		next = "back to the plot"
	}
	a.footer(p, b, "↑↓", "select", "←→", "column", "r", "random clause", "R", "random Masterplot", "enter", next, "?", "help", "q", "quit")
}

// ---- Picker screen ----

func (a *App) drawPicker(p *painter, b uv.Rectangle) {
	bc := a.d.BClause(a.pickFor)
	a.titleBar(p, b, fmt.Sprintf("B %d: %s", bc.Number, bc.Text))

	body := uv.Rect(b.Min.X, b.Min.Y+1, b.Dx(), b.Dy()-2)
	wL := body.Dx() * 55 / 100
	left := uv.Rect(body.Min.X, body.Min.Y, wL, body.Dy())
	right := uv.Rect(body.Min.X+wL, body.Min.Y, body.Dx()-wL, body.Dy())

	note := fmt.Sprintf("%d/%d", a.pick.sel+1, len(a.pickItems))
	inner := p.panel(left, "Choose the main Conflict", note, true)
	w := listWidth(inner)
	// Build rows only near the selection. The list of B 62 has all Conflicts.
	rows := a.windowRows(len(a.pickItems), &a.pick, inner.Dy(), func(i int) row {
		c := a.pickItems[i]
		e := plotto.NewEntry(c, "")
		return a.conflictRow(&e, line{{c.ID, stID}, {"  " + c.Subgroup, stFaint}}, w, 2)
	})
	st := a.pick
	st.sel, st.top = a.pick.sel-rows.offset, a.pick.top-rows.offset
	p.list(inner, rows.rows, &st, true)
	a.pick.top = st.top + rows.offset

	if len(a.pickItems) > 0 {
		c := a.pickItems[a.pick.sel]
		e := plotto.NewEntry(c, "")
		dInner := p.panel(right, "Conflict "+c.ID, "", false)
		p.lines(dInner, a.detail(&e, dInner.Dx()))
	}
	a.footer(p, b, "↑↓", "select", "enter", "add to plot", "r", "random", "/", "search all", "esc", "back", "?", "help", "q", "quit")
}

// rowWindow is a part of a long list. The first row has index offset in the
// full list.
type rowWindow struct {
	rows   []row
	offset int
}

// windowRows builds the rows that can be in view. A long list has more than
// a thousand rows, and each key press draws the screen again.
func (a *App) windowRows(count int, st *listState, height int, build func(i int) row) rowWindow {
	st.clamp(count)
	lo := st.top
	if st.sel < lo {
		lo = st.sel
	}
	if lo < 0 {
		lo = 0
	}
	hi := st.sel + height + 1
	if hi > count {
		hi = count
	}
	if lo > hi {
		lo = hi
	}
	rows := make([]row, 0, hi-lo)
	for i := lo; i < hi; i++ {
		rows = append(rows, build(i))
	}
	return rowWindow{rows: rows, offset: lo}
}

// detail writes all that plotteau knows about a plot entry.
func (a *App) detail(e *plotto.Entry, width int) []line {
	c := e.Conflict
	var out []line
	head := line{{e.Label(), stID}, {"  " + c.Group, stFaint}}
	if c.Subgroup != "" && c.Subgroup != c.Group {
		head = append(head, span{" › " + c.Subgroup, stFaint})
	}
	out = append(out, head)
	if bc := a.d.BClause(c.BClause); bc != nil {
		out = append(out, wrap([]span{{fmt.Sprintf("B %d  %s", bc.Number, bc.Text), stFaint}}, width)...)
	}
	out = append(out, line{})

	v := a.View()
	if len(c.Parts) == 1 {
		out = append(out, wrap(segSpans(v.PartSegments(e, 1), stText), width)...)
	} else {
		for i := range c.Parts {
			base, mark := stText, stID
			if !e.UsesPart(i + 1) {
				base, mark = stFaint, stFaint
			}
			num := fmt.Sprintf("%d", i+1)
			out = append(out, numbered(num, mark, segSpans(v.PartSegments(e, i+1), base), width, 0).lines...)
		}
	}
	out = append(out, line{})

	for _, n := range c.Terminal {
		if cc := a.d.CClause(n); cc != nil {
			st := stGood
			if n == a.plot.Masterplot.C {
				st = stGoodHot
			}
			out = append(out, wrap([]span{{fmt.Sprintf("C%d", n), st}, {" ending: " + cc.Text, stGood}}, width)...)
		}
	}
	if cast := e.Cast(); len(cast) > 0 {
		spans := []span{{"Cast: ", stFaint}}
		for i, s := range cast {
			if i > 0 {
				spans = append(spans, span{" · ", stFaint})
			}
			spans = append(spans, span{s, stSymbol})
			if name := v.Name(s); name != s {
				spans = append(spans, span{" " + name, stBold})
			}
			if ch := a.d.Character(s); ch != nil {
				spans = append(spans, span{" " + ch.Description, stFaint})
			}
		}
		out = append(out, wrap(spans, width)...)
	}
	if len(e.Add) > 0 || len(e.Remove) > 0 {
		note := plotto.ModifierLabel(nil, e.Add, e.Remove)
		out = append(out, wrap([]span{{"Also: " + note, stFaint}}, width)...)
	}
	info := fmt.Sprintf("%d lead-ups · %d carry-ons", len(c.LeadUps), len(e.Suggestions(plotto.CarryOn)))
	if a.opts.Reverse {
		info = fmt.Sprintf("%d lead-ups · %d carry-ons, with reverse links",
			len(a.d.Steps(e, plotto.LeadUp, true)), len(a.d.Steps(e, plotto.CarryOn, true)))
	}
	if e.Origin != "" {
		info = "From " + e.Origin + " · " + info
	}
	out = append(out, wrap([]span{{info, stFaint}}, width)...)
	return out
}

// ---- Overlays ----

// modal clears a centered rectangle and draws a focused panel in it.
func (a *App) modal(p *painter, b uv.Rectangle, w, h int, title, note string) uv.Rectangle {
	if w > b.Dx()-4 {
		w = b.Dx() - 4
	}
	if h > b.Dy()-2 {
		h = b.Dy() - 2
	}
	r := uv.Rect(b.Min.X+(b.Dx()-w)/2, b.Min.Y+(b.Dy()-h)/2, w, h)
	screen.ClearArea(p.scr, r)
	return p.panel(r, title, note, true)
}

func (a *App) drawSearch(p *painter, b uv.Rectangle) {
	s := &a.search
	note := fmt.Sprintf("%d found", len(s.results))
	title := "Search Conflicts"
	if s.title != "" {
		title = s.title
	}
	inner := a.modal(p, b, 110, b.Dy()-2, title, note)

	p.line(inner.Min.X, inner.Min.Y, inner.Dx(), line{{"› ", stAccent}, {s.query, stBold}, {"█", stAccent}})
	filter := line{{"tab", stKey}, {"  all Conflicts", stFaint}}
	if s.terminal != 0 {
		cc := a.d.CClause(s.terminal)
		filter = line{{"tab", stKey}, {"  endings only: ", stFaint}, {fmt.Sprintf("C%d", cc.Number), stGoodHot}, {" " + cc.Text, stGood}}
	} else if s.similar != nil && s.query == "" {
		filter = line{{"The Conflicts with words most like those of " + s.similar.ID + ". Type to search all Conflicts.", stFaint}}
	} else if len(s.subst) > 0 {
		filter = line{{"Each Conflict is shown with " + plotto.ModifierLabel(s.subst.Changes(), nil, nil), stFaint}}
	}
	p.line(inner.Min.X, inner.Min.Y+1, inner.Dx(), filter)

	listRect := uv.Rect(inner.Min.X, inner.Min.Y+3, inner.Dx(), inner.Dy()-4)
	if len(s.results) == 0 {
		p.text(listRect.Min.X, listRect.Min.Y, listRect.Dx(), "No Conflict matches.", stFaint)
	} else {
		w := listWidth(listRect)
		win := a.windowRows(len(s.results), &s.list, listRect.Dy(), func(i int) row {
			c := s.results[i].Conflict
			e := plotto.NewEntry(c, "")
			e.Subst = s.subst
			head := line{{c.ID, stID}, {"  " + c.Subgroup, stFaint}}
			if a.plot.Contains(c.ID) {
				head = append(head, span{" ✓", stGood})
			}
			head = append(head, a.distance(c)...)
			return a.conflictRow(&e, head, w, 2)
		})
		st := listState{sel: s.list.sel - win.offset, top: s.list.top - win.offset}
		p.list(listRect, win.rows, &st, true)
		s.list.top = st.top + win.offset
	}
	action := "add after the selected Conflict"
	if s.terminal != 0 {
		action = "add at the end of the plot"
	}
	if s.onPick != nil {
		action = "choose"
	}
	p.keyHints(inner.Min.X, inner.Max.Y-1, inner.Dx(), "type", "words or an id", "↑↓", "select", "enter", action, "esc", "close")
}

func (a *App) drawPrompt(p *painter, b uv.Rectangle) {
	title := a.prompt.title
	if title == "" {
		title = "Change"
	}
	inner := a.modal(p, b, 84, 8, title, "")
	p.text(inner.Min.X, inner.Min.Y, inner.Dx(), a.prompt.label, stFaint)
	ls := a.prompt.in.lines(stBold, inner.Dx()-2)
	if len(ls) > 3 {
		ls = ls[len(ls)-3:]
	}
	p.text(inner.Min.X, inner.Min.Y+1, 2, "› ", stAccent)
	p.lines(uv.Rect(inner.Min.X+2, inner.Min.Y+1, inner.Dx()-2, 3), ls)
	a.panelFooter(p, inner, "enter", "apply", "esc", "cancel")
}

func (a *App) drawHelp(p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 92, b.Dy()-2, "How Plotto works", "esc to close")
	var ls []line
	for _, para := range helpText {
		switch {
		case para == "":
			ls = append(ls, line{})
		case strings.HasPrefix(para, "# "):
			ls = append(ls, line{{strings.TrimPrefix(para, "# "), stAccent}})
		case strings.Contains(para, "\t"):
			key, desc, _ := strings.Cut(para, "\t")
			const keyW = 16
			pad := keyW - ansi.StringWidth(key)
			if pad < 1 {
				pad = 1
			}
			wrapped := wrap([]span{{desc, stText}}, inner.Dx()-keyW-2)
			for i, l := range wrapped {
				if i == 0 {
					ls = append(ls, append(line{{"  " + key, stKey}, {strings.Repeat(" ", pad), stText}}, l...))
				} else {
					ls = append(ls, append(line{{strings.Repeat(" ", keyW+2), stText}}, l...))
				}
			}
		default:
			ls = append(ls, wrap([]span{{para, stText}}, inner.Dx())...)
		}
	}
	max := len(ls) - inner.Dy()
	if max < 0 {
		max = 0
	}
	if a.helpScroll > max {
		a.helpScroll = max
	}
	p.lines(inner, ls[a.helpScroll:])
}
