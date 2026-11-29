package tui

import (
	"fmt"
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

// conflictRow makes a list row for a Conflict: a head line and a preview of
// the text.
func (a *App) conflictRow(e *plotto.Entry, head line, width, maxLines int) row {
	head = append(head, a.badges(e.Conflict)...)
	ls := wrap(segSpans(e.Segments(), stText), width)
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

	if len(c.Parts) == 1 {
		out = append(out, wrap(segSpans(e.PartSegments(1), stText), width)...)
	} else {
		for i := range c.Parts {
			base, mark := stText, stID
			if !e.UsesPart(i + 1) {
				base, mark = stFaint, stFaint
			}
			num := fmt.Sprintf("%d", i+1)
			out = append(out, numbered(num, mark, segSpans(e.PartSegments(i+1), base), width, 0).lines...)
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
	if e.Origin != "" {
		info = "From " + e.Origin + " · " + info
	}
	out = append(out, wrap([]span{{info, stFaint}}, width)...)
	return out
}

// ---- Explore screen ----

func (a *App) drawExplore(p *painter, b uv.Rectangle) {
	y := b.Min.Y
	a.titleBar(p, b, "")
	if b.Dy() >= 30 {
		p.lines(uv.Rect(b.Min.X+11, y, b.Dx()-12, 3), a.masterplotLines())
		y += 3
	} else {
		p.text(b.Min.X+11, y, b.Dx()-12, a.plot.Masterplot.Sentence(a.d), stText)
		y++
	}

	detailH := b.Dy() * 30 / 100
	if detailH < 7 {
		detailH = 7
	}
	if detailH > 14 {
		detailH = 14
	}
	colsH := b.Max.Y - 1 - detailH - y
	wSide := b.Dx() * 30 / 100
	wMid := b.Dx() - 2*wSide
	rects := [3]uv.Rectangle{
		uv.Rect(b.Min.X, y, wSide, colsH),
		uv.Rect(b.Min.X+wSide, y, wMid, colsH),
		uv.Rect(b.Min.X+wSide+wMid, y, wSide, colsH),
	}
	detailRect := uv.Rect(b.Min.X, y+colsH, b.Dx(), detailH)

	cur := a.current()
	of := ""
	if cur != nil {
		of = " of " + cur.Conflict.ID
	}

	// The side columns: lead-ups on the left, carry-ons on the right.
	var hover *plotto.Suggestion
	for _, col := range []int{colLeadUps, colCarryOns} {
		title := "Lead-ups" + of
		if col == colCarryOns {
			title = "Carry-ons" + of
		}
		sugs := a.suggestions(col)
		note := ""
		if len(sugs) > 0 {
			a.lists[col].clamp(len(sugs))
			note = fmt.Sprintf("%d/%d", a.lists[col].sel+1, len(sugs))
		}
		inner := p.panel(rects[col], title, note, a.col == col)
		w := listWidth(inner)
		if len(sugs) == 0 {
			msg := "The book gives no lead-up here."
			if col == colCarryOns {
				msg = "The book gives no carry-on here."
			}
			if cur == nil {
				msg = ""
			}
			p.lines(inner, wrap([]span{{msg, stFaint}}, inner.Dx()))
			continue
		}
		rows := make([]row, len(sugs))
		for i, s := range sugs {
			first := a.d.Follow(cur, s[0], "")
			head := line{{s.Label(a.d), stID}}
			inPlot := true
			for _, l := range s {
				if !a.plot.Contains(l.Ref) {
					inPlot = false
				}
			}
			if inPlot {
				head = append(head, span{" ✓", stGood})
			}
			if len(s) > 1 {
				last := a.d.Conflict(s[len(s)-1].Ref)
				head = append(head, a.badges(last)...)
				ls := clip(wrap(segSpans(first.Segments(), stText), w), 2, w)
				rows[i] = row{lines: append([]line{head}, ls...)}
			} else {
				rows[i] = a.conflictRow(&first, head, w, 2)
			}
		}
		p.list(inner, rows, &a.lists[col], a.col == col)
		if a.col == col {
			hover = &sugs[a.lists[col].sel]
		}
	}

	// The middle column: the plot.
	note := ""
	if n := len(a.plot.Entries); n > 0 {
		note = fmt.Sprintf("%d/%d", a.lists[colPlot].sel+1, n)
	}
	inner := p.panel(rects[colPlot], "Plot", note, a.col == colPlot)
	if cur == nil {
		p.lines(inner, []line{
			{{"The plot is empty.", stText}},
			{},
			{{"n", stKey}, {"  choose a Conflict of the B Clause", stFaint}},
			{{"/", stKey}, {"  search all Conflicts", stFaint}},
			{{"u", stKey}, {"  undo", stFaint}},
		})
	} else {
		w := listWidth(inner)
		rows := make([]row, len(a.plot.Entries))
		for i := range a.plot.Entries {
			e := &a.plot.Entries[i]
			head := line{{fmt.Sprintf("%d. ", i+1), stFaint}, {e.Label(), stID}}
			r := a.conflictRow(e, head, w, 0)
			r.gap = true
			rows[i] = r
		}
		p.list(inner, rows, &a.lists[colPlot], a.col == colPlot)
	}

	// The detail panel shows the item under the cursor.
	switch {
	case cur == nil:
		p.panel(detailRect, "Detail", "", false)
	case hover != nil:
		title := "Suggestion " + hover.Label(a.d)
		dInner := p.panel(detailRect, title, "", false)
		var ls []line
		if len(*hover) > 1 {
			ls = append(ls, line{{"Compound suggestion: use these Conflicts together, in sequence.", stFaint}}, line{})
		}
		for i, l := range *hover {
			if i > 0 {
				ls = append(ls, line{})
			}
			e := a.d.Follow(cur, l, "")
			ls = append(ls, a.detail(&e, dInner.Dx())...)
		}
		p.lines(dInner, ls)
	default:
		dInner := p.panel(detailRect, "Conflict "+cur.Conflict.ID, "", false)
		p.lines(dInner, a.detail(cur, dInner.Dx()))
	}

	switch a.col {
	case colPlot:
		a.footer(p, b, "↑↓←→", "move", "enter", "carry-ons", "x", "remove", "J/K", "reorder", "1-9", "parts", "o", "option", "c", "change", "e", "endings", "/", "search", "n", "B list", "s", "save", "u", "undo", "m", "masterplot", "?", "help")
	case colLeadUps:
		a.footer(p, b, "↑↓←→", "move", "enter", "add before", "r", "random", "e", "endings", "/", "search", "u", "undo", "s", "save", "?", "help", "q", "quit")
	default:
		a.footer(p, b, "↑↓←→", "move", "enter", "add after", "r", "random", "e", "endings", "/", "search", "u", "undo", "s", "save", "?", "help", "q", "quit")
	}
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
	inner := a.modal(p, b, 110, b.Dy()-2, "Search Conflicts", note)

	p.line(inner.Min.X, inner.Min.Y, inner.Dx(), line{{"› ", stAccent}, {s.query, stBold}, {"█", stAccent}})
	filter := line{{"tab", stKey}, {"  all Conflicts", stFaint}}
	if s.terminal != 0 {
		cc := a.d.CClause(s.terminal)
		filter = line{{"tab", stKey}, {"  endings only: ", stFaint}, {fmt.Sprintf("C%d", cc.Number), stGoodHot}, {" " + cc.Text, stGood}}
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
			head := line{{c.ID, stID}, {"  " + c.Subgroup, stFaint}}
			if a.plot.Contains(c.ID) {
				head = append(head, span{" ✓", stGood})
			}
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
	p.keyHints(inner.Min.X, inner.Max.Y-1, inner.Dx(), "type", "words or an id", "↑↓", "select", "enter", action, "esc", "close")
}

func (a *App) drawPrompt(p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 76, 6, "Change", "")
	p.text(inner.Min.X, inner.Min.Y, inner.Dx(), a.prompt.label, stFaint)
	p.line(inner.Min.X, inner.Min.Y+1, inner.Dx(), line{{"› ", stAccent}, {a.prompt.input, stBold}, {"█", stAccent}})
	if a.status != "" {
		p.text(inner.Min.X, inner.Min.Y+3, inner.Dx(), a.status, stError)
	} else {
		p.keyHints(inner.Min.X, inner.Min.Y+3, inner.Dx(), "enter", "apply", "esc", "cancel")
	}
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
