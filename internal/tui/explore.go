package tui

import (
	"fmt"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/chazu/plotteau/internal/plotto"
)

// shapeLine writes the themes of the plot in a row: the subgroup of each
// beat, in sequence. Beats of one theme that follow each other count as one
// item. The item of the selected beat is in bold.
func (a *App) shapeLine() line {
	l := line{{"Shape  ", stKey}}
	sel := a.lists[colPlot].sel
	for i := 0; i < len(a.plot.Entries); {
		c := a.plot.Entries[i].Conflict
		j := i
		for j+1 < len(a.plot.Entries) && a.plot.Entries[j+1].Conflict.Subgroup == c.Subgroup {
			j++
		}
		if i > 0 {
			l = append(l, span{" → ", stFaint})
		}
		st := themeStyle(c)
		if sel >= i && sel <= j {
			st.Attrs |= uv.AttrBold
			st.Underline = uv.UnderlineSingle
		}
		name := c.Subgroup
		if j > i {
			name += fmt.Sprintf(" ×%d", j-i+1)
		}
		l = append(l, span{name, st})
		i = j + 1
	}
	return l
}

// settingLine writes the setting card on one line.
func (a *App) settingLine() line {
	l := line{{"Setting  ", stKey}}
	for i, f := range a.proj.Setting.Lines() {
		if i > 0 {
			l = append(l, span{" · ", stFaint})
		}
		l = append(l, span{f[1], stText})
	}
	return l
}

// stepRow makes the list row for a step in a side column.
func (a *App) stepRow(cur *plotto.Entry, s plotto.Step, w int) row {
	first := a.d.Take(cur, s, "")[0]
	head := line{{s.Label(a.d), stID}}
	inPlot := true
	for _, l := range s.Links {
		if !a.plot.Contains(l.Ref) {
			inPlot = false
		}
	}
	if inPlot {
		head = append(head, span{" ✓", stGood})
	}
	if s.Reverse {
		head = append(head, span{" ↩", stAccent})
	}
	last := a.d.Conflict(s.Last())
	head = append(head, a.badges(last)...)
	head = append(head, a.distance(last)...)
	if a.opts.Shape && last.Subgroup != cur.Conflict.Subgroup {
		head = append(head, span{" ↷ " + last.Subgroup, themeStyle(last)})
	}
	ls := clip(wrap(segSpans(a.View().Segments(&first), stText), w), 2, w)
	return row{lines: append([]line{head}, ls...)}
}

// plotRow makes the list row for a beat of the plot. The note of the
// writer comes first. The text of the book is faint below it.
func (a *App) plotRow(i, w int) row {
	e := &a.plot.Entries[i]
	head := line{{fmt.Sprintf("%d. ", i+1), stFaint}, {e.Label(), stID}}
	head = append(head, a.badges(e.Conflict)...)
	head = append(head, a.distance(e.Conflict)...)
	ls := []line{head}
	book := wrap(segSpans(a.View().Segments(e), stText), w)
	if e.Note != "" {
		ls = append(ls, wrapText("✎ "+e.Note, stGood, w)...)
		book = clip(wrap(segSpans(a.View().Segments(e), stFaint), w), 2, w)
	}
	return row{lines: append(ls, book...), gap: true}
}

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
	// The project, the shape of the plot and the setting.
	proj := a.projectLine()
	if shape := a.opts.Shape && len(a.plot.Entries) > 0; shape || proj != "" {
		pw := ansi.StringWidth(proj)
		if proj != "" {
			p.text(b.Max.X-1-pw, y, pw, proj, stFaint)
			pw += 2
		}
		if shape {
			p.line(b.Min.X+1, y, b.Dx()-2-pw, a.shapeLine())
		}
		y++
	}
	if !a.proj.Setting.Empty() && b.Dy() >= 24 {
		p.line(b.Min.X+1, y, b.Dx()-2, a.settingLine())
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
	var hover *plotto.Step
	for _, col := range []int{colLeadUps, colCarryOns} {
		title := "Lead-ups" + of
		if col == colCarryOns {
			title = "Carry-ons" + of
		}
		steps := a.steps(col)
		note := ""
		if len(steps) > 0 {
			a.lists[col].clamp(len(steps))
			note = fmt.Sprintf("%d/%d", a.lists[col].sel+1, len(steps))
		}
		inner := p.panel(rects[col], title, note, a.col == col)
		w := listWidth(inner)
		if len(steps) == 0 {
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
		rows := make([]row, len(steps))
		for i, s := range steps {
			rows[i] = a.stepRow(cur, s, w)
		}
		p.list(inner, rows, &a.lists[col], a.col == col)
		if a.col == col {
			hover = &steps[a.lists[col].sel]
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
			rows[i] = a.plotRow(i, w)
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
		if len(hover.Links) > 1 {
			ls = append(ls, line{{"Compound suggestion: use these Conflicts together, in sequence.", stFaint}}, line{})
		}
		if hover.Reverse {
			where := "a lead-up"
			if a.col == colLeadUps {
				where = "a carry-on"
			}
			ls = append(ls, wrap([]span{{"↩ Reverse link: ", stAccent},
				{fmt.Sprintf("the book names %s as %s in the list of %s, and not here.", cur.Conflict.ID, where, hover.Last()), stFaint}}, dInner.Dx())...)
			ls = append(ls, line{})
		}
		for i, e := range a.d.Take(cur, *hover, "") {
			if i > 0 {
				ls = append(ls, line{})
			}
			ls = append(ls, a.detail(&e, dInner.Dx())...)
		}
		p.lines(dInner, ls)
	default:
		rect := detailRect
		if a.opts.Questions && b.Dx() >= 100 {
			wAsk := b.Dx() * 40 / 100
			rect = uv.Rect(detailRect.Min.X, detailRect.Min.Y, detailRect.Dx()-wAsk, detailH)
			a.drawAsk(p, uv.Rect(rect.Max.X, detailRect.Min.Y, wAsk, detailH))
		}
		dInner := p.panel(rect, "Conflict "+cur.Conflict.ID, "", false)
		p.lines(dInner, a.detail(cur, dInner.Dx()))
	}

	switch a.col {
	case colPlot:
		a.footer(p, b, "i", "your version", "a", "questions", "enter", "carry-ons", "x", "remove", "b", "bridge", "f", "fork", "C", "cast", "t", "setting", "v", "viewpoint", "U", "unmask", "L", "alike", "p", "Claude", "s", "save", "u", "undo", "?", "help")
	case colLeadUps:
		a.footer(p, b, "↑↓←→", "move", "enter", "add before", "r", "random", "e", "endings", "/", "search", "u", "undo", "s", "save", "?", "help", "q", "quit")
	default:
		a.footer(p, b, "↑↓←→", "move", "enter", "add after", "r", "random", "e", "endings", "/", "search", "u", "undo", "s", "save", "?", "help", "q", "quit")
	}
}

// drawAsk shows the first questions about the selected beat.
func (a *App) drawAsk(p *painter, r uv.Rectangle) {
	inner := p.panel(r, "Ask", "a to answer", false)
	var ls []line
	for _, q := range a.View().Questions(a.plot, a.lists[colPlot].sel) {
		ls = append(ls, wrap([]span{{"? ", stAccent}, {q.Text, stText}}, inner.Dx())...)
	}
	p.lines(inner, clip(ls, inner.Dy(), inner.Dx()))
}
