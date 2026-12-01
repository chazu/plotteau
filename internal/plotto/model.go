// Package plotto holds the Plotto data model and the rules that operate on it.
//
// The words follow the book. A Masterplot has an A Clause, a B Clause and a
// C Clause. A Conflict is one situation. A broken Conflict has two or more
// parts. A lead-up is a Conflict that the book suggests before another
// Conflict. A carry-on is a Conflict that the book suggests after it.
package plotto

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Dataset is the full set of Plotto data.
type Dataset struct {
	Meta       Meta        `json:"meta"`
	Characters []Character `json:"characters"`
	AClauses   []Clause    `json:"aClauses"`
	BClauses   []BClause   `json:"bClauses"`
	CClauses   []Clause    `json:"cClauses"`
	Conflicts  []*Conflict `json:"conflicts"`

	byID   map[string]*Conflict
	bySym  map[string]*Character
	byTerm map[int][]*Conflict

	revLead  map[string][]revLink
	revCarry map[string][]revLink
	graphs   [2]*Graph
	simOnce  sync.Once
	sim      *simIndex
}

// Meta records where the data came from.
type Meta struct {
	Title   string   `json:"title"`
	Sources []Source `json:"sources"`
}

// Source is one upstream file that the importer read.
type Source struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Commit  string `json:"commit,omitempty"`
	License string `json:"license,omitempty"`
}

// Character is one character symbol, for example A-3.
type Character struct {
	Symbol      string `json:"symbol"`
	Sex         string `json:"sex"`
	Description string `json:"description"`
}

// Clause is an A Clause or a C Clause.
type Clause struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

// BClause is a B Clause and the Conflicts that the book lists below it.
type BClause struct {
	Number    int      `json:"number"`
	Text      string   `json:"text"`
	Conflicts []string `json:"conflicts,omitempty"`
}

// Conflict is one Plotto situation.
type Conflict struct {
	ID       string `json:"id"`
	Group    string `json:"group"`
	Subgroup string `json:"subgroup"`
	// BClause is the number of the B Clause that this Conflict exemplifies.
	BClause int `json:"bClause,omitempty"`
	// Terminal lists the C Clauses that this Conflict can terminate.
	Terminal []int        `json:"terminal,omitempty"`
	Parts    []Part       `json:"parts"`
	LeadUps  []Suggestion `json:"leadUps,omitempty"`
	CarryOns []Suggestion `json:"carryOns,omitempty"`
}

// Part is one section of a Conflict. The book marks the end of each part
// with stars.
type Part struct {
	// Text is the text of the part. Character symbols are in braces: {A-3}.
	Text string `json:"text"`
	// Options are alternative endings for Text.
	Options []string `json:"options,omitempty"`
	// Inline holds the references that the book puts inside the text.
	Inline []Suggestion `json:"inline,omitempty"`
}

// Suggestion is one reference group from the book. Two or more links make a
// compound suggestion: the Conflicts are used together, in sequence.
type Suggestion []Link

// Link is a reference to a Conflict, with the modifiers that the book gives.
type Link struct {
	Ref string `json:"ref"`
	// Parts selects parts of a broken Conflict. Empty means all parts.
	Parts []int `json:"parts,omitempty"`
	// Option selects one option of the part. Zero means no selection.
	Option int `json:"option,omitempty"`
	// Change lists the symbol changes ("ch A to B").
	Change []Change `json:"change,omitempty"`
	// Add lists the characters to add ("add B").
	Add []string `json:"add,omitempty"`
	// Remove lists the things to remove ("eliminate X").
	Remove []string `json:"remove,omitempty"`
}

// Change replaces one symbol or phrase with another.
type Change struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Load reads a Dataset from JSON and builds its indexes.
func Load(r io.Reader) (*Dataset, error) {
	var d Dataset
	if err := json.NewDecoder(r).Decode(&d); err != nil {
		return nil, fmt.Errorf("decode plotto data: %w", err)
	}
	if err := d.Index(); err != nil {
		return nil, err
	}
	return &d, nil
}

// Index builds the lookup tables and checks that each link resolves.
func (d *Dataset) Index() error {
	d.byID = make(map[string]*Conflict, len(d.Conflicts))
	for _, c := range d.Conflicts {
		if _, dup := d.byID[c.ID]; dup {
			return fmt.Errorf("duplicate conflict id %q", c.ID)
		}
		d.byID[c.ID] = c
	}
	d.bySym = make(map[string]*Character, len(d.Characters))
	for i := range d.Characters {
		d.bySym[d.Characters[i].Symbol] = &d.Characters[i]
	}
	d.byTerm = make(map[int][]*Conflict)
	for _, c := range d.Conflicts {
		for _, n := range c.Terminal {
			d.byTerm[n] = append(d.byTerm[n], c)
		}
		for _, s := range c.AllSuggestions() {
			for _, l := range s {
				if _, ok := d.byID[l.Ref]; !ok {
					return fmt.Errorf("conflict %s: link to unknown conflict %q", c.ID, l.Ref)
				}
			}
		}
	}
	for _, b := range d.BClauses {
		for _, id := range b.Conflicts {
			if _, ok := d.byID[id]; !ok {
				return fmt.Errorf("B clause %d: unknown conflict %q", b.Number, id)
			}
		}
	}
	d.indexReverse()
	d.graphs = [2]*Graph{}
	return nil
}

// Conflict returns the Conflict with the given id, or nil.
func (d *Dataset) Conflict(id string) *Conflict { return d.byID[id] }

// Character returns the character with the given symbol, or nil.
func (d *Dataset) Character(sym string) *Character { return d.bySym[sym] }

// AClause returns the A Clause with the given number, or nil.
func (d *Dataset) AClause(n int) *Clause { return clauseByNumber(d.AClauses, n) }

// CClause returns the C Clause with the given number, or nil.
func (d *Dataset) CClause(n int) *Clause { return clauseByNumber(d.CClauses, n) }

// BClause returns the B Clause with the given number, or nil.
func (d *Dataset) BClause(n int) *BClause {
	for i := range d.BClauses {
		if d.BClauses[i].Number == n {
			return &d.BClauses[i]
		}
	}
	return nil
}

// ConflictsFor returns the Conflicts that the book lists below a B Clause.
// A B Clause with no list (B 62, "any sort of complication") gives all
// Conflicts.
func (d *Dataset) ConflictsFor(b int) []*Conflict {
	bc := d.BClause(b)
	if bc == nil || len(bc.Conflicts) == 0 {
		return d.Conflicts
	}
	out := make([]*Conflict, 0, len(bc.Conflicts))
	for _, id := range bc.Conflicts {
		out = append(out, d.byID[id])
	}
	return out
}

func clauseByNumber(cs []Clause, n int) *Clause {
	for i := range cs {
		if cs[i].Number == n {
			return &cs[i]
		}
	}
	return nil
}

// AllSuggestions returns the lead-ups, the carry-ons and the inline
// references of the Conflict.
func (c *Conflict) AllSuggestions() []Suggestion {
	var out []Suggestion
	out = append(out, c.LeadUps...)
	out = append(out, c.CarryOns...)
	for _, p := range c.Parts {
		out = append(out, p.Inline...)
	}
	return out
}

// IsTerminalFor reports whether the Conflict can terminate C Clause n.
func (c *Conflict) IsTerminalFor(n int) bool {
	for _, t := range c.Terminal {
		if t == n {
			return true
		}
	}
	return false
}

// Symbols returns the character symbols in the Conflict text, in order of
// first use.
func (c *Conflict) Symbols() []string {
	var out []string
	seen := map[string]bool{}
	add := func(text string) {
		for _, seg := range ParseText(text) {
			if seg.Symbol && !seen[seg.Text] {
				seen[seg.Text] = true
				out = append(out, seg.Text)
			}
		}
	}
	for _, p := range c.Parts {
		add(p.Text)
		for _, o := range p.Options {
			add(o)
		}
	}
	return out
}

// Number returns the numeric part of a Conflict id ("1227b" gives 1227).
func Number(id string) int {
	n, _ := strconv.Atoi(strings.TrimRight(id, "abcdefghijklmnopqrstuvwxyz"))
	return n
}

// Label writes the link in the notation of the book, for example
// "1106 -* ch B to A".
func (l Link) Label(c *Conflict) string {
	var b strings.Builder
	b.WriteString(l.Ref)
	total := 0
	if c != nil {
		total = len(c.Parts)
	}
	if s := PartsLabel(l.Parts, total); s != "" {
		b.WriteString(" " + s)
	}
	if l.Option > 0 {
		fmt.Fprintf(&b, " opt %d", l.Option)
	}
	if m := ModifierLabel(l.Change, l.Add, l.Remove); m != "" {
		b.WriteString(" " + m)
	}
	return b.String()
}

// Label writes the suggestion in the notation of the book. The book joins the
// links of a compound suggestion with semicolons.
func (s Suggestion) Label(d *Dataset) string {
	parts := make([]string, len(s))
	for i, l := range s {
		parts[i] = l.Label(d.Conflict(l.Ref))
	}
	return strings.Join(parts, "; ")
}

// PartsLabel writes a part selection in the star notation of the book.
// Parts 1 of 2 gives "-*". Part 2 of 2 gives "*-**". All parts give "".
func PartsLabel(parts []int, total int) string {
	if len(parts) == 0 || (total > 0 && len(parts) >= total) {
		return ""
	}
	sorted := append([]int(nil), parts...)
	sort.Ints(sorted)
	for i := 1; i < len(sorted); i++ {
		if sorted[i] != sorted[i-1]+1 {
			// The star notation has no form for a selection with a gap.
			strs := make([]string, len(sorted))
			for j, p := range sorted {
				strs[j] = strconv.Itoa(p)
			}
			return "parts " + strings.Join(strs, ",")
		}
	}
	first, last := sorted[0], sorted[len(sorted)-1]
	return strings.Repeat("*", first-1) + "-" + strings.Repeat("*", last)
}

// ModifierLabel writes symbol changes, additions and removals in the notation
// of the book: "ch A to B & A-4 to A", "tr A & B", "add B", "eliminate X".
func ModifierLabel(change []Change, add, remove []string) string {
	var mods []string
	lastChange := false
	used := make([]bool, len(change))
	for i, c := range change {
		if used[i] {
			continue
		}
		swapped := false
		for j := i + 1; j < len(change); j++ {
			if !used[j] && change[j].From == c.To && change[j].To == c.From {
				used[j] = true
				swapped = true
				break
			}
		}
		switch {
		case swapped:
			mods = append(mods, "tr "+c.From+" & "+c.To)
			lastChange = false
		case lastChange:
			// The book writes "ch" one time for a run of changes.
			mods = append(mods, c.From+" to "+c.To)
		default:
			mods = append(mods, "ch "+c.From+" to "+c.To)
			lastChange = true
		}
	}
	for _, a := range add {
		mods = append(mods, "add "+a)
	}
	for _, r := range remove {
		mods = append(mods, "eliminate "+r)
	}
	return strings.Join(mods, " & ")
}
