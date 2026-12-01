package plotto

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

// testData is a small dataset in the shape of the book.
func testData(t *testing.T) *Dataset {
	t.Helper()
	d := &Dataset{
		Characters: []Character{
			{Symbol: "A", Sex: "male", Description: "male protagonist"},
			{Symbol: "B", Sex: "female", Description: "female protagonist"},
			{Symbol: "A-3", Sex: "male", Description: "male rival or enemy of A"},
			{Symbol: "F-A", Sex: "male", Description: "father of A"},
			{Symbol: "F-B", Sex: "male", Description: "father of B"},
		},
		AClauses: []Clause{{1, "A Person in Love"}},
		BClauses: []BClause{{Number: 1, Text: "Engaging in a difficult enterprise", Conflicts: []string{"10"}}, {Number: 2, Text: "Becoming involved in any sort of complication"}},
		CClauses: []Clause{{1, "Pays a grim penalty."}, {2, "Emerges happily."}},
		Conflicts: []*Conflict{
			{ID: "10", Group: "Love", Subgroup: "Beginning", BClause: 1,
				Parts: []Part{
					{Text: "{A}, poor, loves {B}."},
					{Text: "{A} pretends to be rich.", Inline: []Suggestion{{{Ref: "40"}}}},
				},
				LeadUps:  []Suggestion{{{Ref: "20", Parts: []int{1}, Change: []Change{{"B", "A"}}}}},
				CarryOns: []Suggestion{{{Ref: "30"}, {Ref: "20", Parts: []int{2}}}, {{Ref: "40", Change: []Change{{"A", "A-3"}}}}},
			},
			{ID: "20", Group: "Love", Subgroup: "Beginning", BClause: 2,
				Parts:    []Part{{Text: "{B} asks {F-B}, her father, for help."}, {Text: "{B} wins."}},
				CarryOns: []Suggestion{{{Ref: "40", Change: []Change{{"A", "B"}}}}},
			},
			{ID: "30", Group: "Enterprise", Subgroup: "Misfortune", BClause: 2, Terminal: []int{2},
				Parts: []Part{{Text: "{A} is commanded to", Options: []string{"leave ; or,", "stay."}}},
			},
			{ID: "40", Group: "Enterprise", Subgroup: "Misfortune", BClause: 2, Terminal: []int{1},
				Parts: []Part{{Text: "{A} loses his wife to {A-3}."}},
			},
		},
	}
	if err := d.Index(); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestParseText(t *testing.T) {
	got := ParseText("{A}, poor, loves {B}’s sister.")
	want := []Segment{{"A", true}, {", poor, loves ", false}, {"B", true}, {"’s sister.", false}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
	if p := Plain(got); p != "A, poor, loves B’s sister." {
		t.Fatalf("plain: %q", p)
	}
}

func TestSubst(t *testing.T) {
	tests := []struct {
		name    string
		changes []Change
		text    string
		want    string
	}{
		{"change", []Change{{"A", "B"}}, "{A} meets {A-3}.", "B meets A-3."},
		{"transpose", []Change{{"A", "B"}, {"B", "A"}}, "{A} loves {B}.", "B loves A."},
		{"relative follows protagonist", []Change{{"A", "B"}}, "{A} asks {F-A}.", "B asks F-B."},
		{"relative with its own change", []Change{{"A", "B"}, {"F-A", "A-3"}}, "{A} asks {F-A}.", "B asks A-3."},
		{"relative stays for other targets", []Change{{"A", "A-3"}}, "{A} asks {F-A}.", "A-3 asks F-A."},
		{"phrase", []Change{{"wife", "sweetheart"}}, "{A} loses his wife.", "A loses his sweetheart."},
		{"none", nil, "{A} waits.", "A waits."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Plain(NewSubst(tt.changes).Apply(ParseText(tt.text)))
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSubstThen(t *testing.T) {
	// The link changes A-3 to A. The parent entry changes A to B.
	link := NewSubst([]Change{{"A-3", "A"}})
	parent := NewSubst([]Change{{"A", "B"}})
	got := Plain(link.Then(parent).Apply(ParseText("{A-3} hides from {A}.")))
	if got != "B hides from B." {
		t.Fatalf("got %q", got)
	}
	// A change and its reverse leave no change.
	if s := NewSubst([]Change{{"A", "B"}}).Then(NewSubst([]Change{{"B", "A"}})); len(s) != 1 || s["B"] != "A" {
		t.Fatalf("got %v", s)
	}
}

func TestSymmetric(t *testing.T) {
	tests := []struct {
		name string
		in   []Change
		want Subst
	}{
		{"change becomes transposition", []Change{{"A", "B"}}, Subst{"A": "B", "B": "A"}},
		{"transposition stays", []Change{{"A", "B"}, {"B", "A"}}, Subst{"A": "B", "B": "A"}},
		{"chain stays", []Change{{"A", "B"}, {"B", "A-3"}}, Subst{"A": "B", "B": "A-3", "A-3": "A"}},
		{"two sources for one target stay", []Change{{"A", "B"}, {"A-3", "B"}}, Subst{"A": "B", "A-3": "B"}},
		{"phrase stays", []Change{{"wife", "sweetheart"}}, Subst{"wife": "sweetheart"}},
	}
	for _, tt := range tests {
		if got := NewSubst(tt.in).Symmetric(); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

// A Conflict that follows a changed Conflict keeps its characters apart.
func TestFollowKeepsCharactersApart(t *testing.T) {
	d := testData(t)
	// Conflict 40 has only A and A-3. Put it in the plot with A changed to B.
	parent := NewEntry(d.Conflict("40"), "")
	parent.Subst = NewSubst([]Change{{"A", "B"}})
	// Conflict 10 has A and B. The parent's A is now B, so B becomes A.
	child := d.Follow(&parent, Link{Ref: "10", Parts: []int{1}}, "")
	if got := child.Text(); got != "B, poor, loves A." {
		t.Fatalf("got %q", got)
	}
	if got := child.Label(); got != "10 -* tr A & B" {
		t.Fatalf("label: %q", got)
	}
	// The label shows only the changes that have an effect on the text.
	if got := parent.Label(); got != "40 ch A to B" {
		t.Fatalf("parent label: %q", got)
	}
}

func TestParseModifiers(t *testing.T) {
	tests := []struct {
		in   string
		want []Change
	}{
		{"ch A to B", []Change{{"A", "B"}}},
		{"tr A & B", []Change{{"A", "B"}, {"B", "A"}}},
		{"ch A to B & A-4 to A", []Change{{"A", "B"}, {"A-4", "A"}}},
		{"ch A-3 to A & tr B & B-3", []Change{{"A-3", "A"}, {"B", "B-3"}, {"B-3", "B"}}},
		{"ch CH to A", []Change{{"CH", "A"}}},
	}
	for _, tt := range tests {
		got, err := ParseModifiers(tt.in)
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%q: got %v, %v", tt.in, got, err)
		}
	}
	for _, bad := range []string{"", "A to B", "ch A", "tr A", "swap A B"} {
		if _, err := ParseModifiers(bad); err == nil {
			t.Errorf("%q: expected an error", bad)
		}
	}
}

func TestLabels(t *testing.T) {
	tests := []struct {
		parts []int
		total int
		want  string
	}{
		{nil, 2, ""}, {[]int{1}, 2, "-*"}, {[]int{2}, 2, "*-**"}, {[]int{1, 2}, 3, "-**"},
		{[]int{2, 3}, 3, "*-***"}, {[]int{1, 2}, 2, ""}, {[]int{1, 3}, 3, "parts 1,3"},
	}
	for _, tt := range tests {
		if got := PartsLabel(tt.parts, tt.total); got != tt.want {
			t.Errorf("PartsLabel(%v, %d) = %q, want %q", tt.parts, tt.total, got, tt.want)
		}
	}
	got := ModifierLabel([]Change{{"A", "B"}, {"B", "A"}, {"A-4", "A-2"}}, []string{"B-3"}, []string{"X"})
	if want := "tr A & B & ch A-4 to A-2 & add B-3 & eliminate X"; got != want {
		t.Errorf("ModifierLabel = %q, want %q", got, want)
	}
	if got := ModifierLabel([]Change{{"A", "B"}, {"A-4", "A"}}, nil, nil); got != "ch A to B & A-4 to A" {
		t.Errorf("ModifierLabel = %q", got)
	}
	// The label reads back as the same changes.
	if back, err := ParseModifiers("ch A to B & A-4 to A"); err != nil || len(back) != 2 {
		t.Errorf("ParseModifiers of a label: %v, %v", back, err)
	}
	d := testData(t)
	if got := d.Conflict("10").CarryOns[0].Label(d); got != "30; 20 *-**" {
		t.Errorf("suggestion label = %q", got)
	}
}

func TestFollowAndEntry(t *testing.T) {
	d := testData(t)
	main := NewEntry(d.Conflict("10"), "start")
	if got := main.Text(); got != "A, poor, loves B. A pretends to be rich." {
		t.Fatalf("main text: %q", got)
	}

	lead := d.Follow(&main, d.Conflict("10").LeadUps[0][0], "lead-up of 10")
	if got := lead.Text(); got != "A asks F-A, her father, for help." {
		t.Fatalf("lead text: %q", got)
	}
	if got := lead.Label(); got != "20 -* ch B to A" {
		t.Fatalf("lead label: %q", got)
	}

	// The changes of the parent entry apply to the Conflicts that it suggests.
	next := d.Follow(&lead, d.Conflict("20").CarryOns[0][0], "")
	if got := next.Text(); got != "A loses his wife to A-3." {
		t.Fatalf("composed text: %q", got)
	}

	// The inline reference of part 2 comes back with the carry-ons.
	if n := len(main.Suggestions(CarryOn)); n != 3 {
		t.Fatalf("carry-ons with inline: %d", n)
	}
	main.TogglePart(2)
	if n := len(main.Suggestions(CarryOn)); n != 2 {
		t.Fatalf("carry-ons with part 2 off: %d", n)
	}
	if got := main.Label(); got != "10 -*" {
		t.Fatalf("label with part 2 off: %q", got)
	}
	main.TogglePart(1) // The last part must stay.
	if !main.UsesPart(1) {
		t.Fatal("the entry lost its last part")
	}
	main.TogglePart(2)
	if len(main.Parts) != 0 {
		t.Fatalf("all parts should give an empty selection, got %v", main.Parts)
	}
}

func TestOptions(t *testing.T) {
	d := testData(t)
	e := NewEntry(d.Conflict("30"), "")
	if got := e.Text(); got != "A is commanded to (1) leave; (2) stay." {
		t.Fatalf("all options: %q", got)
	}
	e.CycleOption()
	if got := e.Text(); got != "A is commanded to leave." {
		t.Fatalf("option 1: %q", got)
	}
	e.CycleOption()
	e.CycleOption()
	if e.Option != 0 {
		t.Fatalf("option should cycle back to 0, got %d", e.Option)
	}
}

func TestPlotEdit(t *testing.T) {
	d := testData(t)
	p := &Plot{Masterplot: Masterplot{1, 1, 2}}
	p.Insert(0, NewEntry(d.Conflict("10"), ""))
	p.Insert(0, NewEntry(d.Conflict("20"), ""))
	p.Insert(9, NewEntry(d.Conflict("30"), ""))
	ids := func() string {
		var s []string
		for _, e := range p.Entries {
			s = append(s, e.Conflict.ID)
		}
		return strings.Join(s, " ")
	}
	if ids() != "20 10 30" {
		t.Fatalf("after insert: %s", ids())
	}
	clone := p.Clone()
	p.Move(0, 1)
	p.Remove(2)
	if ids() != "10 20" {
		t.Fatalf("after move and remove: %s", ids())
	}
	if len(clone.Entries) != 3 || clone.Entries[0].Conflict.ID != "20" {
		t.Fatal("the clone changed with the plot")
	}
	if got := strings.Join(p.Cast(), " "); got != "A B F-B" {
		t.Fatalf("cast: %q", got)
	}
	if s := p.Masterplot.Sentence(d); s != "A Person in Love, engaging in a difficult enterprise, emerges happily." {
		t.Fatalf("sentence: %q", s)
	}
	proj := &Project{Plots: []*Plot{p}}
	md := proj.Markdown(d, proj.View(d))
	for _, want := range []string{"- A 1: A Person in Love,", "1. **10.** A, poor, loves B.", "- F-B (father of B)"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
}

func TestSearch(t *testing.T) {
	d := testData(t)
	ids := func(ms []Match) string {
		var s []string
		for _, m := range ms {
			s = append(s, m.Conflict.ID)
		}
		return strings.Join(s, " ")
	}
	if got := ids(d.Search("40", 0, nil)); got != "40" {
		t.Errorf("by id: %q", got)
	}
	if got := ids(d.Search("wife loses", 0, nil)); got != "40" {
		t.Errorf("by words: %q", got)
	}
	if got := ids(d.Search("", 2, nil)); got != "30" {
		t.Errorf("terminal for C 2: %q", got)
	}
	// With the cast A and A-3, the Conflict that uses both comes first.
	if got := ids(d.Search("", 0, []string{"A", "A-3"})); !strings.HasPrefix(got, "40") {
		t.Errorf("cast order: %q", got)
	}
}

func TestGenerate(t *testing.T) {
	d := testData(t)
	p := Generate(d, Masterplot{1, 1, 2}, 3, rand.New(rand.NewPCG(1, 1)))
	if len(p.Entries) < 3 {
		t.Fatalf("got %d entries", len(p.Entries))
	}
	if p.Entries[0].Conflict.ID != "20" || p.Entries[1].Conflict.ID != "10" {
		t.Fatalf("expected the lead-up before the main Conflict:\n%s", p.Outline(d))
	}
	// B 2 has no list of its own, so all Conflicts are candidates.
	if n := len(d.ConflictsFor(2)); n != 4 {
		t.Fatalf("ConflictsFor(2) = %d", n)
	}
}

func TestIndexRejectsUnknownLink(t *testing.T) {
	d := &Dataset{Conflicts: []*Conflict{{ID: "1", Parts: []Part{{Text: "x"}}, LeadUps: []Suggestion{{{Ref: "2"}}}}}}
	if err := d.Index(); err == nil {
		t.Fatal("expected an error for a link to an unknown Conflict")
	}
}
