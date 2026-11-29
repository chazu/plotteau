package plotto

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
)

// Masterplot is a choice of one A Clause, one B Clause and one C Clause.
// Any A Clause can go with any B Clause and any C Clause.
type Masterplot struct {
	A, B, C int
}

// Sentence writes the Masterplot as one sentence.
func (m Masterplot) Sentence(d *Dataset) string {
	a, b, c := d.AClause(m.A), d.BClause(m.B), d.CClause(m.C)
	if a == nil || b == nil || c == nil {
		return ""
	}
	return clauseText(a.Text) + ", " + lowerFirst(clauseText(b.Text)) + ", " + lowerFirst(clauseText(c.Text)) + "."
}

// RandomMasterplot picks the three Clauses at random.
func RandomMasterplot(d *Dataset, rng *rand.Rand) Masterplot {
	return Masterplot{
		A: d.AClauses[rng.IntN(len(d.AClauses))].Number,
		B: d.BClauses[rng.IntN(len(d.BClauses))].Number,
		C: d.CClauses[rng.IntN(len(d.CClauses))].Number,
	}
}

func clauseText(s string) string { return strings.TrimRight(strings.TrimSpace(s), ".,") }

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// Entry is one Conflict in a plot, with the manipulations that apply to it.
type Entry struct {
	Conflict *Conflict
	// Parts selects parts of a broken Conflict. Empty means all parts.
	Parts []int
	// Option selects one option of a part that has options. Zero shows all.
	Option int
	// Subst holds the symbol changes for this entry.
	Subst Subst
	// Add and Remove are notes from the link that suggested this entry.
	Add, Remove []string
	// Origin tells how the entry came into the plot.
	Origin string
}

// NewEntry makes an entry for a Conflict with no manipulations.
func NewEntry(c *Conflict, origin string) Entry {
	return Entry{Conflict: c, Origin: origin}
}

// Follow makes the entry for a link that parent suggests.
//
// The link changes the symbols of the linked Conflict to agree with parent.
// The changes of parent then apply as well, as transpositions.
func (d *Dataset) Follow(parent *Entry, l Link, origin string) Entry {
	e := Entry{
		Conflict: d.Conflict(l.Ref),
		Parts:    append([]int(nil), l.Parts...),
		Option:   l.Option,
		Subst:    NewSubst(l.Change),
		Add:      append([]string(nil), l.Add...),
		Remove:   append([]string(nil), l.Remove...),
		Origin:   origin,
	}
	if parent != nil {
		e.Subst = e.Subst.Then(parent.Subst.Symmetric())
	}
	return e
}

// visibleChanges returns the changes that have an effect on the entry text.
// The entry can hold more changes, which it passes to the Conflicts that it
// suggests.
func (e *Entry) visibleChanges() []Change {
	if len(e.Subst) == 0 {
		return nil
	}
	symbols := map[string]bool{}
	for _, s := range e.Conflict.Symbols() {
		symbols[s] = true
	}
	text := conflictText(e.Conflict)
	var out []Change
	for _, c := range e.Subst.Changes() {
		if symbols[c.From] || (!isSymbol(c.From) && strings.Contains(text, c.From)) {
			out = append(out, c)
		}
	}
	return out
}

// UsesPart reports whether the entry uses part n (the first part is 1).
func (e *Entry) UsesPart(n int) bool {
	if len(e.Parts) == 0 {
		return true
	}
	for _, p := range e.Parts {
		if p == n {
			return true
		}
	}
	return false
}

// TogglePart adds or removes part n. The entry always keeps one part.
func (e *Entry) TogglePart(n int) {
	total := len(e.Conflict.Parts)
	if n < 1 || n > total || total < 2 {
		return
	}
	var parts []int
	for p := 1; p <= total; p++ {
		if e.UsesPart(p) != (p == n) {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return
	}
	if len(parts) == total {
		parts = nil
	}
	e.Parts = parts
}

// OptionCount returns the largest number of options in a part in use.
func (e *Entry) OptionCount() int {
	n := 0
	for i, p := range e.Conflict.Parts {
		if e.UsesPart(i+1) && len(p.Options) > n {
			n = len(p.Options)
		}
	}
	return n
}

// CycleOption selects the next option. After the last option, it shows all.
func (e *Entry) CycleOption() {
	n := e.OptionCount()
	if n == 0 {
		return
	}
	e.Option = (e.Option + 1) % (n + 1)
}

// Segments returns the text of the entry, with parts, option and symbol
// changes applied.
func (e *Entry) Segments() []Segment {
	var out []Segment
	for i := range e.Conflict.Parts {
		if !e.UsesPart(i + 1) {
			continue
		}
		if len(out) > 0 {
			out = append(out, Segment{Text: " "})
		}
		out = append(out, e.PartSegments(i+1)...)
	}
	return out
}

// PartSegments returns the text of part n (the first part is 1), with the
// option and the symbol changes applied.
func (e *Entry) PartSegments(n int) []Segment {
	if n < 1 || n > len(e.Conflict.Parts) {
		return nil
	}
	p := e.Conflict.Parts[n-1]
	out := e.Subst.Apply(ParseText(p.Text))
	switch {
	case len(p.Options) == 0:
	case e.Option >= 1 && e.Option <= len(p.Options):
		out = append(out, Segment{Text: " "})
		out = append(out, e.Subst.Apply(ParseText(cleanOption(p.Options[e.Option-1], true)))...)
	default:
		for j, o := range p.Options {
			out = append(out, Segment{Text: fmt.Sprintf(" (%d) ", j+1)})
			out = append(out, e.Subst.Apply(ParseText(cleanOption(o, j == len(p.Options)-1)))...)
		}
	}
	return out
}

// Text returns the text of the entry as a plain string.
func (e *Entry) Text() string { return Plain(e.Segments()) }

// cleanOption removes the joining words that the book puts at the end of an
// option ("; or,").
func cleanOption(o string, last bool) string {
	o = strings.TrimSpace(o)
	for {
		t := strings.TrimRight(o, " ;,")
		t = strings.TrimSuffix(t, " or")
		t = strings.TrimRight(t, " ;,")
		if t == o {
			break
		}
		o = t
	}
	if last && !strings.HasSuffix(o, ".") {
		return o + "."
	}
	if !last {
		return strings.TrimSuffix(o, ".") + ";"
	}
	return o
}

// Label writes the entry in the notation of the book, for example
// "364d *-** ch A to B".
func (e *Entry) Label() string {
	s := e.Conflict.ID
	if p := PartsLabel(e.Parts, len(e.Conflict.Parts)); p != "" {
		s += " " + p
	}
	if e.Option > 0 {
		s += fmt.Sprintf(" opt %d", e.Option)
	}
	if m := ModifierLabel(e.visibleChanges(), e.Add, e.Remove); m != "" {
		s += " " + m
	}
	return s
}

// Cast returns the character symbols in the entry text, after changes.
func (e *Entry) Cast() []string {
	var out []string
	seen := map[string]bool{}
	for _, seg := range e.Segments() {
		if seg.Symbol && !seen[seg.Text] {
			seen[seg.Text] = true
			out = append(out, seg.Text)
		}
	}
	return out
}

// Kind tells which list of a Conflict a suggestion comes from.
type Kind int

// The kinds of suggestion.
const (
	LeadUp Kind = iota
	CarryOn
)

// Suggestions returns the suggestions of the entry for one direction.
//
// The book puts some references inside the Conflict text. Those references
// are complementary situations, and they come back with the carry-ons.
func (e *Entry) Suggestions(k Kind) []Suggestion {
	if k == LeadUp {
		return e.Conflict.LeadUps
	}
	out := append([]Suggestion(nil), e.Conflict.CarryOns...)
	for i, p := range e.Conflict.Parts {
		if e.UsesPart(i + 1) {
			out = append(out, p.Inline...)
		}
	}
	return out
}

// Plot is a Masterplot and the sequence of Conflicts that exemplifies it.
type Plot struct {
	Masterplot Masterplot
	Entries    []Entry
}

// Clone returns a deep copy of the plot.
func (p *Plot) Clone() *Plot {
	out := &Plot{Masterplot: p.Masterplot, Entries: make([]Entry, len(p.Entries))}
	for i, e := range p.Entries {
		e.Parts = append([]int(nil), e.Parts...)
		e.Subst = e.Subst.clone()
		e.Add = append([]string(nil), e.Add...)
		e.Remove = append([]string(nil), e.Remove...)
		out.Entries[i] = e
	}
	return out
}

// Insert puts entries into the plot at index i.
func (p *Plot) Insert(i int, es ...Entry) {
	if i < 0 {
		i = 0
	}
	if i > len(p.Entries) {
		i = len(p.Entries)
	}
	out := make([]Entry, 0, len(p.Entries)+len(es))
	out = append(out, p.Entries[:i]...)
	out = append(out, es...)
	out = append(out, p.Entries[i:]...)
	p.Entries = out
}

// Remove deletes the entry at index i.
func (p *Plot) Remove(i int) {
	if i < 0 || i >= len(p.Entries) {
		return
	}
	p.Entries = append(p.Entries[:i:i], p.Entries[i+1:]...)
}

// Move exchanges the entry at index i with the entry at index j.
func (p *Plot) Move(i, j int) bool {
	if i < 0 || j < 0 || i >= len(p.Entries) || j >= len(p.Entries) || i == j {
		return false
	}
	p.Entries[i], p.Entries[j] = p.Entries[j], p.Entries[i]
	return true
}

// Contains reports whether the plot uses the Conflict.
func (p *Plot) Contains(id string) bool {
	for _, e := range p.Entries {
		if e.Conflict.ID == id {
			return true
		}
	}
	return false
}

// Cast returns the character symbols of all entries, in order of first use.
func (p *Plot) Cast() []string {
	var out []string
	seen := map[string]bool{}
	for i := range p.Entries {
		for _, s := range p.Entries[i].Cast() {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// Markdown writes the plot as a Markdown outline.
func (p *Plot) Markdown(d *Dataset) string {
	var b strings.Builder
	b.WriteString("# Plotto plot\n\n")
	m := p.Masterplot
	if a, bc, c := d.AClause(m.A), d.BClause(m.B), d.CClause(m.C); a != nil && bc != nil && c != nil {
		b.WriteString("## Masterplot\n\n")
		fmt.Fprintf(&b, "- A %d: %s,\n", a.Number, clauseText(a.Text))
		fmt.Fprintf(&b, "- B %d: %s,\n", bc.Number, clauseText(bc.Text))
		fmt.Fprintf(&b, "- C %d: %s.\n\n", c.Number, clauseText(c.Text))
	}
	b.WriteString("## Conflicts\n\n")
	for i := range p.Entries {
		e := &p.Entries[i]
		fmt.Fprintf(&b, "%d. **%s.** %s\n", i+1, e.Label(), e.Text())
	}
	if cast := p.Cast(); len(cast) > 0 {
		b.WriteString("\n## Characters\n\n")
		for _, s := range cast {
			if ch := d.Character(s); ch != nil {
				fmt.Fprintf(&b, "- %s: %s\n", s, ch.Description)
			} else {
				fmt.Fprintf(&b, "- %s\n", s)
			}
		}
	}
	return b.String()
}

// Outline writes the plot as plain text for a terminal.
func (p *Plot) Outline(d *Dataset) string {
	var b strings.Builder
	if s := p.Masterplot.Sentence(d); s != "" {
		b.WriteString(s + "\n\n")
	}
	for i := range p.Entries {
		e := &p.Entries[i]
		fmt.Fprintf(&b, "%s. %s\n", e.Label(), e.Text())
	}
	return b.String()
}

// Generate builds a plot with no input from the user.
//
// The book calls three Conflicts the simplest combination: the main Conflict,
// one lead-up before it and one carry-on after it. Generate starts from a
// random Conflict of the B Clause. It then adds lead-ups before the plot and
// carry-ons after the plot, in turn, until the plot has length Conflicts or
// no suggestion is left. A carry-on that terminates the C Clause has
// priority for the last position.
func Generate(d *Dataset, m Masterplot, length int, rng *rand.Rand) *Plot {
	p := &Plot{Masterplot: m}
	pool := d.ConflictsFor(m.B)
	if len(pool) == 0 {
		return p
	}
	p.Entries = []Entry{NewEntry(pool[rng.IntN(len(pool))], fmt.Sprintf("B clause %d", m.B))}

	pick := func(parent *Entry, k Kind, wantTerminal bool) []Entry {
		var fresh, terminal []Suggestion
		for _, s := range parent.Suggestions(k) {
			used := false
			for _, l := range s {
				if p.Contains(l.Ref) {
					used = true
				}
			}
			if used {
				continue
			}
			fresh = append(fresh, s)
			if d.Conflict(s[len(s)-1].Ref).IsTerminalFor(m.C) {
				terminal = append(terminal, s)
			}
		}
		if wantTerminal && len(terminal) > 0 {
			fresh = terminal
		}
		if len(fresh) == 0 {
			return nil
		}
		s := fresh[rng.IntN(len(fresh))]
		origin := "lead-up of " + parent.Conflict.ID
		if k == CarryOn {
			origin = "carry-on of " + parent.Conflict.ID
		}
		es := make([]Entry, len(s))
		for i, l := range s {
			es[i] = d.Follow(parent, l, origin)
		}
		return es
	}

	backDone, fwdDone := false, false
	back := true
	for len(p.Entries) < length && !(backDone && fwdDone) {
		if back && !backDone {
			if es := pick(&p.Entries[0], LeadUp, false); es != nil {
				p.Insert(0, es...)
			} else {
				backDone = true
			}
		} else if !fwdDone {
			last := len(p.Entries) >= length-1
			if es := pick(&p.Entries[len(p.Entries)-1], CarryOn, last); es != nil {
				p.Insert(len(p.Entries), es...)
			} else {
				fwdDone = true
			}
		}
		back = !back
	}
	return p
}

// Match is one search result.
type Match struct {
	Conflict *Conflict
	Score    int
}

// Search finds Conflicts by id or by words in the text.
//
// If terminal is not zero, Search returns only Conflicts that terminate that
// C Clause. The cast holds the character symbols of the current plot. A
// Conflict whose characters are in the cast comes first. This is the method
// of the book's Classification by Symbols.
func (d *Dataset) Search(query string, terminal int, cast []string) []Match {
	words := strings.Fields(strings.ToLower(query))
	inCast := map[string]bool{}
	for _, s := range cast {
		inCast[s] = true
	}
	var out []Match
	for _, c := range d.Conflicts {
		// A C Clause with no list (C 15, "meets any fate") accepts any Conflict.
		if terminal != 0 && len(d.byTerm[terminal]) > 0 && !c.IsTerminalFor(terminal) {
			continue
		}
		score := 0
		if len(words) > 0 {
			text := strings.ToLower(conflictText(c))
			id := strings.ToLower(c.ID)
			ok := true
			for _, w := range words {
				switch {
				case id == w:
					score += 1000
				case strings.HasPrefix(id, w) && Number(c.ID) == Number(w):
					score += 500
				case strings.Contains(text, w):
					score += 10
				default:
					ok = false
				}
			}
			if !ok {
				continue
			}
		}
		if len(inCast) > 0 {
			for _, s := range c.Symbols() {
				if inCast[s] {
					score += 2
				} else {
					score--
				}
			}
		}
		out = append(out, Match{Conflict: c, Score: score})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

func conflictText(c *Conflict) string {
	var b strings.Builder
	for _, p := range c.Parts {
		b.WriteString(Plain(ParseText(p.Text)))
		b.WriteByte(' ')
		for _, o := range p.Options {
			b.WriteString(Plain(ParseText(o)))
			b.WriteByte(' ')
		}
	}
	b.WriteString(c.Group + " " + c.Subgroup)
	return b.String()
}
