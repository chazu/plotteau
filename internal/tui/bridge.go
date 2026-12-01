package tui

import (
	"fmt"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/chazu/plotteau/internal/plotto"
)

// The targets of a bridge.
const (
	bridgeNext = iota // the next beat of the plot
	bridgeEnding
	bridgeChosen
)

// bridgePanel finds chains of Conflicts from the selected beat to a target,
// and puts the chain that the user chooses into the plot.
type bridgePanel struct {
	from   int
	mode   int
	target *plotto.Conflict
	paths  []plotto.Path
	list   listState
	scroll int
}

func (a *App) openBridge() {
	if a.current() == nil {
		a.fail("the plot is empty")
		return
	}
	bp := &bridgePanel{from: a.lists[colPlot].sel, mode: bridgeEnding}
	if bp.hasNext(a) {
		bp.mode = bridgeNext
	}
	bp.find(a)
	a.open(bp)
}

func (bp *bridgePanel) hasNext(a *App) bool { return bp.from+1 < len(a.plot.Entries) }

// find looks for chains to the target. A second call can give other chains
// of the same length.
func (bp *bridgePanel) find(a *App) {
	from := &a.plot.Entries[bp.from]
	inPlot := a.plot.Contains
	var target func(id string) bool
	switch bp.mode {
	case bridgeNext:
		next := a.plot.Entries[bp.from+1].Conflict.ID
		target = func(id string) bool { return id == next }
	case bridgeEnding:
		c := a.plot.Masterplot.C
		target = func(id string) bool { return a.d.Conflict(id).IsTerminalFor(c) && !inPlot(id) }
	default:
		target = func(id string) bool { return id == bp.target.ID }
	}
	paths := a.d.Graph(a.opts.Reverse).Bridge(from, target, inPlot, 10, a.rng)
	bp.paths = paths[:0]
	for _, pa := range paths {
		// A chain to the next beat must put a Conflict between the two.
		if bp.mode == bridgeNext && len(pa.IDs()) < 2 {
			continue
		}
		bp.paths = append(bp.paths, pa)
	}
	bp.list, bp.scroll = listState{}, 0
}

func (bp *bridgePanel) key(a *App, key, text string) {
	switch key {
	case "up", "k", "down", "j", "home", "g", "end", "G":
		moveKey(key, &bp.list, len(bp.paths))
		bp.scroll = 0
	case "pgup":
		bp.scroll -= 5
	case "pgdown":
		bp.scroll += 5
	case "esc", "b":
		a.closeOverlay()
	case "tab":
		for {
			bp.mode = (bp.mode + 1) % 3
			if (bp.mode == bridgeNext && !bp.hasNext(a)) || (bp.mode == bridgeChosen && bp.target == nil) {
				continue
			}
			break
		}
		bp.find(a)
	case "r":
		bp.find(a)
	case "/":
		a.openSearch(searchState{
			title: "Bridge to which Conflict?",
			onPick: func(c *plotto.Conflict) {
				bp.target, bp.mode = c, bridgeChosen
				bp.find(a)
			},
		})
	case "enter":
		if len(bp.paths) == 0 {
			return
		}
		from := &a.plot.Entries[bp.from]
		es := a.d.Walk(from, bp.paths[bp.list.sel].Steps, "bridge from "+from.Conflict.ID)
		if bp.mode == bridgeNext {
			es = es[:len(es)-1] // The target is in the plot already.
		}
		a.snapshot()
		a.plot.Insert(bp.from+1, es...)
		a.selectEntry(bp.from + len(es))
		a.col = colPlot
		a.overlay, a.panel = overlayNone, nil
		a.say("added a bridge of %d Conflicts (u to undo)", len(es))
	}
}

func (bp *bridgePanel) draw(a *App, p *painter, b uv.Rectangle) {
	inner := a.modal(p, b, 124, b.Dy()-2, "Bridge", fmt.Sprintf("%d chains", len(bp.paths)))
	w := inner.Dx()
	v := a.View()
	from := &a.plot.Entries[bp.from]

	short := func(e *plotto.Entry) []span {
		return append([]span{{e.Conflict.ID + " ", stID}}, segSpans(v.Segments(e), stFaint)...)
	}
	label := func(name string, spans []span) line {
		return numbered(name, stKey, spans, w, 1).lines[0]
	}
	head := []line{label("From", short(from))}
	var to []span
	switch bp.mode {
	case bridgeNext:
		to = append(to, span{"the next beat: ", stText})
		to = append(to, short(&a.plot.Entries[bp.from+1])...)
	case bridgeEnding:
		cc := a.d.CClause(a.plot.Masterplot.C)
		to = append(to, span{fmt.Sprintf("an ending of C %d: ", cc.Number), stText}, span{cc.Text, stGood})
	default:
		e := plotto.NewEntry(bp.target, "")
		to = append(to, short(&e)...)
	}
	head = append(head, label("To  ", to))
	n := p.lines(inner, head)
	area := body(inner, n+1)

	if len(bp.paths) == 0 {
		msg := "No chain of suggestions goes there in nine steps or less."
		if !a.opts.Reverse {
			msg += " The reverse links are off: with them, more chains exist (O for the options)."
		}
		p.lines(area, wrap([]span{{msg, stText}}, w))
		a.panelFooter(p, inner, "tab", "other target", "/", "choose a target", "esc", "close")
		return
	}

	rows := make([]row, len(bp.paths))
	for i, pa := range bp.paths {
		ids := line{{from.Conflict.ID, stFaint}}
		var themes []span
		last := from.Conflict.Subgroup
		for _, s := range pa.Steps {
			for _, l := range s.Links {
				arrow := " → "
				if s.Reverse {
					arrow = " ↩ "
				}
				c := a.d.Conflict(l.Ref)
				st := stID
				if a.plot.Contains(l.Ref) {
					st = stFaint
				}
				ids = append(ids, span{arrow, stFaint}, span{l.Ref, st})
				if c.Subgroup != last {
					if len(themes) > 0 {
						themes = append(themes, span{" → ", stFaint})
					}
					themes = append(themes, span{c.Subgroup, themeStyle(c)})
					last = c.Subgroup
				}
			}
		}
		ids = append(ids, a.badges(a.d.Conflict(pa.Steps[len(pa.Steps)-1].Last()))...)
		ls := []line{ids}
		if len(themes) > 0 {
			ls = append(ls, clip(wrap(append([]span{{"  ", stText}}, themes...), w-2), 1, w-2)...)
		}
		rows[i] = row{lines: ls}
	}
	// The list takes the rows that it needs, and no more than half the panel.
	listH := 0
	for _, r := range rows {
		listH += r.height()
	}
	if max := area.Dy() / 2; listH > max {
		listH = max
	}
	listRect := uv.Rect(area.Min.X, area.Min.Y, w, listH)
	p.list(listRect, rows, &bp.list, true)

	// The text of the selected chain.
	textRect := uv.Rect(area.Min.X, area.Min.Y+listH+1, w, area.Dy()-listH-1)
	es := a.d.Walk(from, bp.paths[bp.list.sel].Steps, "")
	if bp.mode == bridgeNext {
		// The chain ends at a beat of the plot. Show that beat as it is there.
		es[len(es)-1] = a.plot.Entries[bp.from+1]
	}
	var ls []line
	for i := range es {
		e := &es[i]
		st := stText
		if a.plot.Contains(e.Conflict.ID) {
			st = stFaint
		}
		ls = append(ls, numbered(fmt.Sprintf("%-6s", e.Conflict.ID), stID, segSpans(v.Segments(e), st), w, 0).lines...)
	}
	p.scrolled(textRect, ls, &bp.scroll)
	a.panelFooter(p, inner, "↑↓", "chain", "enter", "put it in the plot", "tab", "other target", "/", "choose a target", "r", "other chains", "esc", "close")
}
