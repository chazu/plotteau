package plotto

import (
	"sort"
	"strings"
)

// Segment is a run of Conflict text. Symbol is true for a character symbol.
type Segment struct {
	Text   string
	Symbol bool
}

// ParseText splits template text into segments. A character symbol is in
// braces in the template: "{A}, poor, is in love with {B}."
func ParseText(text string) []Segment {
	var out []Segment
	for len(text) > 0 {
		open := strings.IndexByte(text, '{')
		if open < 0 {
			out = append(out, Segment{Text: text})
			break
		}
		end := strings.IndexByte(text[open:], '}')
		if end < 0 {
			out = append(out, Segment{Text: text})
			break
		}
		if open > 0 {
			out = append(out, Segment{Text: text[:open]})
		}
		out = append(out, Segment{Text: text[open+1 : open+end], Symbol: true})
		text = text[open+end+1:]
	}
	return out
}

// Plain joins segments into a string with no braces.
func Plain(segs []Segment) string {
	var b strings.Builder
	for _, s := range segs {
		b.WriteString(s.Text)
	}
	return b.String()
}

// Subst is a set of symbol changes. All changes apply at the same time, so
// {A: B, B: A} transposes A and B.
type Subst map[string]string

// NewSubst makes a Subst from a list of changes.
func NewSubst(changes []Change) Subst {
	if len(changes) == 0 {
		return nil
	}
	s := make(Subst, len(changes))
	for _, c := range changes {
		if c.From != c.To {
			s[c.From] = c.To
		}
	}
	return s
}

// Lookup returns the replacement for a symbol.
//
// The relatives of a protagonist follow the protagonist. If A changes to B
// and F-A has no change of its own, F-A changes to F-B.
func (s Subst) Lookup(sym string) string {
	if to, ok := s[sym]; ok {
		return to
	}
	if i := strings.LastIndexByte(sym, '-'); i > 0 {
		rel, who := sym[:i], sym[i+1:]
		if who == "A" || who == "B" {
			if to, ok := s[who]; ok && (to == "A" || to == "B") {
				return rel + "-" + to
			}
		}
	}
	return sym
}

// Then returns the Subst that applies s first and then next.
//
// A link changes the symbols of the linked Conflict to agree with the
// Conflict that holds the link. If that Conflict is itself changed in the
// plot, the two sets of changes apply in sequence.
func (s Subst) Then(next Subst) Subst {
	if len(s) == 0 {
		return next.clone()
	}
	if len(next) == 0 {
		return s.clone()
	}
	out := make(Subst, len(s)+len(next))
	for from, to := range s {
		out[from] = next.Lookup(to)
	}
	for from, to := range next {
		if _, ok := s[from]; !ok {
			out[from] = to
		}
	}
	for from, to := range out {
		if from == to {
			delete(out, from)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Symmetric returns s with each change made into a transposition where that
// is possible: if A changes to B and B has no change of its own, B changes
// to A. A chain closes in the same way: A to B and B to A-3 give A-3 to A.
//
// A link changes only the symbols that its Conflict needs. A Conflict further
// along the chain can use more symbols. Without the transposition, a change
// of A to B gives "B loves B" in a Conflict that has A and B.
func (s Subst) Symmetric() Subst {
	if len(s) == 0 {
		return nil
	}
	out := s.clone()
	targets := map[string]int{}
	for _, to := range s {
		targets[to]++
	}
	for _, c := range s.Changes() {
		if targets[c.From] > 0 {
			continue // Not the start of a chain.
		}
		end, ok := c.From, true
		for steps := 0; ; steps++ {
			to, has := s[end]
			if !has {
				break
			}
			if !isSymbol(end) || !isSymbol(to) || targets[to] > 1 || steps > len(s) {
				ok = false
				break
			}
			end = to
		}
		if ok && end != c.From {
			out[end] = c.From
		}
	}
	return out
}

// isSymbol reports whether s has the form of a character symbol, such as
// A, A-3, F-B or BX.
func isSymbol(s string) bool {
	if s == "" || len(s) > 7 {
		return false
	}
	for _, r := range s {
		if !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') && r != '-' {
			return false
		}
	}
	return s[0] >= 'A' && s[0] <= 'Z'
}

func (s Subst) clone() Subst {
	if len(s) == 0 {
		return nil
	}
	out := make(Subst, len(s))
	for k, v := range s {
		out[k] = v
	}
	return out
}

// Changes returns the changes in a stable order.
func (s Subst) Changes() []Change {
	out := make([]Change, 0, len(s))
	for from, to := range s {
		out = append(out, Change{From: from, To: to})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].From < out[j].From })
	return out
}

// Apply changes the symbols and phrases in segments.
//
// A change whose From is a character symbol replaces that symbol. Other
// changes replace a phrase in the plain text, for example "wife" to
// "sweetheart".
func (s Subst) Apply(segs []Segment) []Segment {
	if len(s) == 0 {
		return segs
	}
	symbols := map[string]bool{}
	for _, seg := range segs {
		if seg.Symbol {
			symbols[seg.Text] = true
		}
	}
	var phrases []Change
	for _, c := range s.Changes() {
		if !symbols[c.From] {
			phrases = append(phrases, c)
		}
	}
	// Replace the longest phrase first, so that "wife of A-8" wins over "wife".
	sort.SliceStable(phrases, func(i, j int) bool { return len(phrases[i].From) > len(phrases[j].From) })

	out := make([]Segment, 0, len(segs))
	for _, seg := range segs {
		if seg.Symbol {
			out = append(out, Segment{Text: s.Lookup(seg.Text), Symbol: true})
			continue
		}
		out = append(out, replacePhrases(seg.Text, phrases)...)
	}
	return out
}

// replacePhrases replaces each phrase in text. The replacement text becomes a
// symbol segment, so that a second phrase cannot change it again.
func replacePhrases(text string, phrases []Change) []Segment {
	segs := []Segment{{Text: text}}
	for _, p := range phrases {
		var next []Segment
		for _, seg := range segs {
			if seg.Symbol || !strings.Contains(seg.Text, p.From) {
				next = append(next, seg)
				continue
			}
			pieces := strings.Split(seg.Text, p.From)
			for i, piece := range pieces {
				if i > 0 {
					next = append(next, Segment{Text: p.To, Symbol: true})
				}
				if piece != "" {
					next = append(next, Segment{Text: piece})
				}
			}
		}
		segs = next
	}
	return segs
}
