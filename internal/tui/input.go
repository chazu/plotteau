package tui

import (
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
)

// textInput is an editable text with a cursor.
type textInput struct {
	r   []rune
	cur int
}

func newInput(s string) textInput {
	r := []rune(s)
	return textInput{r: r, cur: len(r)}
}

func (t *textInput) String() string { return string(t.r) }

func (t *textInput) insert(s string) {
	ins := []rune(s)
	out := make([]rune, 0, len(t.r)+len(ins))
	out = append(out, t.r[:t.cur]...)
	out = append(out, ins...)
	out = append(out, t.r[t.cur:]...)
	t.r, t.cur = out, t.cur+len(ins)
}

func (t *textInput) remove(from, to int) {
	if from < 0 {
		from = 0
	}
	if to > len(t.r) {
		to = len(t.r)
	}
	if from >= to {
		return
	}
	t.r = append(t.r[:from:from], t.r[to:]...)
	t.cur = from
}

// key applies an editing key. It reports whether it used the key.
func (t *textInput) key(key, text string) bool {
	switch key {
	case "backspace":
		t.remove(t.cur-1, t.cur)
	case "delete":
		cur := t.cur
		t.remove(t.cur, t.cur+1)
		t.cur = cur
	case "left":
		if t.cur > 0 {
			t.cur--
		}
	case "right":
		if t.cur < len(t.r) {
			t.cur++
		}
	case "home", "ctrl+a":
		t.cur = 0
	case "end", "ctrl+e":
		t.cur = len(t.r)
	case "ctrl+u":
		t.r, t.cur = nil, 0
	case "ctrl+w":
		i := t.cur
		for i > 0 && t.r[i-1] == ' ' {
			i--
		}
		for i > 0 && t.r[i-1] != ' ' && t.r[i-1] != '\n' {
			i--
		}
		t.remove(i, t.cur)
	default:
		if text == "" {
			return false
		}
		t.insert(text)
	}
	return true
}

// lines wraps the text to a width and shows the cursor. A line break in the
// text starts a new paragraph.
func (t *textInput) lines(base uv.Style, width int) []line {
	cursor := uv.Style{Attrs: base.Attrs | uv.AttrReverse}
	var out []line
	pos := 0
	paras := strings.Split(string(t.r), "\n")
	for _, para := range paras {
		r := []rune(para)
		rel := t.cur - pos
		var spans []span
		switch {
		case rel < 0 || rel > len(r):
			spans = []span{{para, base}}
		case rel == len(r) || r[rel] == ' ':
			// A block shows the cursor at a space or at the end.
			spans = []span{{string(r[:rel]), base}, {"█", stAccent}, {string(r[rel:]), base}}
		default:
			spans = []span{{string(r[:rel]), base}, {string(r[rel : rel+1]), cursor}, {string(r[rel+1:]), base}}
		}
		ls := wrap(spans, width)
		if len(ls) == 0 {
			ls = []line{{}}
		}
		out = append(out, ls...)
		pos += len(r) + 1
	}
	return out
}

// wrapText wraps plain text that can have line breaks.
func wrapText(text string, st uv.Style, width int) []line {
	var out []line
	for _, para := range strings.Split(text, "\n") {
		ls := wrap([]span{{para, st}}, width)
		if len(ls) == 0 {
			ls = []line{{}}
		}
		out = append(out, ls...)
	}
	return out
}
