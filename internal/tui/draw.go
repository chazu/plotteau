package tui

import (
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/ultraviolet/screen"
	"github.com/charmbracelet/x/ansi"

	"github.com/chazu/plotteau/internal/plotto"
)

// The styles use the 16 base colors, so they follow the terminal theme.
var (
	stText    = uv.Style{}
	stFaint   = uv.Style{Attrs: uv.AttrFaint}
	stBold    = uv.Style{Attrs: uv.AttrBold}
	stSymbol  = uv.Style{Fg: ansi.Yellow}
	stID      = uv.Style{Fg: ansi.Cyan, Attrs: uv.AttrBold}
	stAccent  = uv.Style{Fg: ansi.Magenta, Attrs: uv.AttrBold}
	stGood    = uv.Style{Fg: ansi.Green}
	stGoodHot = uv.Style{Fg: ansi.Green, Attrs: uv.AttrBold | uv.AttrReverse}
	stError   = uv.Style{Fg: ansi.Red, Attrs: uv.AttrBold}
	stKey     = uv.Style{Fg: ansi.Cyan}
)

// span is a run of text with one style.
type span struct {
	text  string
	style uv.Style
}

// line is one row of spans.
type line []span

func (l line) width() int {
	w := 0
	for _, s := range l {
		w += ansi.StringWidth(s.text)
	}
	return w
}

// segSpans converts Conflict text to spans. Character symbols get the
// symbol style.
func segSpans(segs []plotto.Segment, base uv.Style) []span {
	out := make([]span, 0, len(segs))
	for _, s := range segs {
		st := base
		if s.Symbol {
			st = stSymbol
			st.Attrs |= base.Attrs &^ uv.AttrFaint
		}
		out = append(out, span{s.Text, st})
	}
	return out
}

// wrap breaks spans into lines of the given width. It breaks only at spaces.
// A word that is longer than the width goes on a line of its own.
func wrap(spans []span, width int) []line {
	if width < 1 {
		width = 1
	}
	// A word is a list of spans, because one word can have two styles
	// ("A" and "’s" in "A’s").
	var words [][]span
	var word []span
	flush := func() {
		if len(word) > 0 {
			words = append(words, word)
			word = nil
		}
	}
	for _, s := range spans {
		parts := strings.Split(s.text, " ")
		for i, p := range parts {
			if i > 0 {
				flush()
			}
			if p != "" {
				word = append(word, span{p, s.style})
			}
		}
	}
	flush()

	var lines []line
	var cur line
	curW := 0
	for _, w := range words {
		ww := line(w).width()
		if curW > 0 && curW+1+ww > width {
			lines = append(lines, cur)
			cur, curW = nil, 0
		}
		if curW > 0 {
			// The space takes the style of the word before it only when the
			// next word has the same style.
			st := stText
			if cur[len(cur)-1].style.Equal(&w[0].style) {
				st = w[0].style
			}
			cur = append(cur, span{" ", st})
			curW++
		}
		cur = append(cur, w...)
		curW += ww
	}
	if len(cur) > 0 {
		lines = append(lines, cur)
	}
	return lines
}

// clip keeps at most max lines. It puts an ellipsis at the end when it
// removes lines.
func clip(lines []line, max, width int) []line {
	if len(lines) <= max || max < 1 {
		return lines
	}
	out := append([]line(nil), lines[:max]...)
	last := append(line(nil), out[max-1]...)
	for last.width() > width-1 && len(last) > 0 {
		last = last[:len(last)-1]
	}
	out[max-1] = append(last, span{"…", stFaint})
	return out
}

// painter draws on a screen.
type painter struct {
	scr uv.Screen
	ctx *screen.Context
}

func newPainter(scr uv.Screen) *painter {
	return &painter{scr: scr, ctx: screen.NewContext(scr)}
}

// text draws a string at x, y. It draws no more than maxw cells. It returns
// the number of cells that it used.
func (p *painter) text(x, y, maxw int, s string, st uv.Style) int {
	if maxw <= 0 || s == "" {
		return 0
	}
	b := p.scr.Bounds()
	if y < b.Min.Y || y >= b.Max.Y || x >= b.Max.X {
		return 0
	}
	if ansi.StringWidth(s) > maxw {
		s = ansi.Truncate(s, maxw, "…")
	}
	p.ctx.SetStyle(st)
	p.ctx.DrawString(s, x, y)
	return ansi.StringWidth(s)
}

// line draws a line of spans at x, y in no more than maxw cells.
func (p *painter) line(x, y, maxw int, l line) {
	used := 0
	for _, s := range l {
		if used >= maxw {
			return
		}
		used += p.text(x+used, y, maxw-used, s.text, s.style)
	}
}

// lines draws lines in a rectangle, from the top. It returns the number of
// rows that it drew.
func (p *painter) lines(r uv.Rectangle, ls []line) int {
	n := 0
	for i, l := range ls {
		if i >= r.Dy() {
			break
		}
		p.line(r.Min.X, r.Min.Y+i, r.Dx(), l)
		n++
	}
	return n
}

// panel draws a box with a title and returns the area inside the box.
// The note goes at the right end of the top border.
func (p *painter) panel(r uv.Rectangle, title, note string, focused bool) uv.Rectangle {
	if r.Dx() < 4 || r.Dy() < 2 {
		return uv.Rectangle{}
	}
	border, head := stFaint, stBold
	if focused {
		border, head = stAccent, stAccent
	}
	x0, y0, x1, y1 := r.Min.X, r.Min.Y, r.Max.X-1, r.Max.Y-1
	horiz := strings.Repeat("─", r.Dx()-2)
	p.text(x0, y0, r.Dx(), "╭"+horiz+"╮", border)
	p.text(x0, y1, r.Dx(), "╰"+horiz+"╯", border)
	for y := y0 + 1; y < y1; y++ {
		p.text(x0, y, 1, "│", border)
		p.text(x1, y, 1, "│", border)
	}
	if title != "" {
		p.text(x0+2, y0, r.Dx()-4, " "+title+" ", head)
	}
	if note != "" {
		nw := ansi.StringWidth(note) + 2
		tw := ansi.StringWidth(title) + 4
		if nw+tw+2 < r.Dx() {
			p.text(x1-1-nw, y0, nw, " "+note+" ", stFaint)
		}
	}
	return uv.Rect(x0+2, y0+1, r.Dx()-4, r.Dy()-2)
}

// listState holds the selection and the scroll position of a list.
type listState struct {
	sel int
	top int
}

// move changes the selection by delta and keeps it in range.
func (s *listState) move(delta, count int) {
	s.sel += delta
	s.clamp(count)
}

func (s *listState) clamp(count int) {
	if s.sel >= count {
		s.sel = count - 1
	}
	if s.sel < 0 {
		s.sel = 0
	}
}

// row is one item of a list. A row can have two or more lines.
type row struct {
	lines []line
	gap   bool // an empty line after the row
}

func (r row) height() int {
	h := len(r.lines)
	if r.gap {
		h++
	}
	return h
}

// list draws rows in a rectangle. It scrolls so that the selected row is in
// view. A marker in the left column shows the selected row.
func (p *painter) list(r uv.Rectangle, rows []row, st *listState, focused bool) {
	if r.Dx() < 3 || r.Dy() < 1 || len(rows) == 0 {
		return
	}
	st.clamp(len(rows))
	if st.top > st.sel {
		st.top = st.sel
	}
	if st.top < 0 {
		st.top = 0
	}
	for st.top < st.sel {
		h := 0
		for i := st.top; i <= st.sel; i++ {
			h += len(rows[i].lines)
			if i < st.sel && rows[i].gap {
				h++
			}
		}
		if h <= r.Dy() {
			break
		}
		st.top++
	}
	y := r.Min.Y
	for i := st.top; i < len(rows) && y < r.Max.Y; i++ {
		for _, l := range rows[i].lines {
			if y >= r.Max.Y {
				break
			}
			if i == st.sel {
				if focused {
					p.text(r.Min.X, y, 1, "▌", stAccent)
				} else {
					p.text(r.Min.X, y, 1, "│", stFaint)
				}
			}
			p.line(r.Min.X+2, y, r.Dx()-2, l)
			y++
		}
		if rows[i].gap {
			y++
		}
	}
}

// listWidth returns the text width of a list in a rectangle.
func listWidth(r uv.Rectangle) int { return r.Dx() - 2 }

// keyHints draws a row of key hints: pairs of key and description.
func (p *painter) keyHints(x, y, maxw int, hints ...string) {
	used := 0
	for i := 0; i+1 < len(hints); i += 2 {
		need := ansi.StringWidth(hints[i]) + 1 + ansi.StringWidth(hints[i+1]) + 3
		if used+need > maxw+3 {
			return
		}
		used += p.text(x+used, y, maxw-used, hints[i], stKey)
		used += p.text(x+used, y, maxw-used, " "+hints[i+1], stFaint)
		used += p.text(x+used, y, maxw-used, "   ", stText)
	}
}
