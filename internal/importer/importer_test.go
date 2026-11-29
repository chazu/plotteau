package importer

import (
	"reflect"
	"strings"
	"testing"

	"github.com/chazu/plotteau/internal/plotto"
)

const xmlFixture = `<?xml version='1.0' encoding='UTF-8'?>
<plotto>
  <characters>
    <character designation="A" sex="male">male protagonist</character>
    <character designation="B" sex="female">female protagonist</character>
  </characters>
  <subjects><subject number="1"><description>A Person in Love</description></subject></subjects>
  <predicates>
    <predicate number="1"><description>Engaging in a difficult enterprise</description>
      <conflict-link ref="1a" category="Love" subcategory="Beginning"/></predicate>
    <predicate number="2"><description>Falling in love</description></predicate>
  </predicates>
  <outcomes>
    <outcome number="1"><description>Pays a grim penalty.</description></outcome>
    <outcome number="9"><description>Achieves success.</description></outcome>
  </outcomes>
  <conflicts>
    <conflict id="1a" category="Love" subcategory="Beginning">
      <permutations>
        <permutation number="1"><description><character-link ref="A">A</character-link>, poor,
          loves <character-link ref="B">B</character-link> , and waits.</description></permutation>
        <permutation number="2">
          <description><character-link ref="A">A</character-link> is told to</description>
          <option>leave ; or,</option><option>stay.</option>
          <includes><group mode="choose"><conflict-link ref="2" category="x" subcategory="y"/></group></includes>
        </permutation>
      </permutations>
      <lead-ups>
        <group mode="choose">
          <conflict-link ref="1b" category="x" subcategory="y"/>
          <conflict-link ref="2" category="x" subcategory="y" permutations="1 2" option="2">
            <transform from="B" to="A"/><add>A-3</add><remove>prison cell</remove>
          </conflict-link>
        </group>
      </lead-ups>
      <carry-ons>
        <group mode="include">
          <conflict-link ref="1b" category="x" subcategory="y"/>
          <conflict-link ref="2" category="x" subcategory="y"/>
        </group>
      </carry-ons>
    </conflict>
    <conflict id="1b" category="Love" subcategory="Beginning">
      <permutations><permutation number="1"><description><character-link ref="B">B</character-link> waits.</description></permutation></permutations>
      <lead-ups></lead-ups><carry-ons></carry-ons>
    </conflict>
    <conflict id="2" category="Love" subcategory="Beginning">
      <permutations><permutation number="1"><description><character-link ref="A">A</character-link> marries <character-link ref="B">B</character-link>.</description></permutation></permutations>
      <lead-ups></lead-ups><carry-ons></carry-ons>
    </conflict>
  </conflicts>
</plotto>`

const txtFixture = `INTRODUCTION
(9) This line is before the Conflicts and is not a terminal entry 1a

ConflictGroup{Love}

B{1} Engaging in a Difficult Enterprise

Conflict{1}

(a) PRE: (1b) (2)
A, poor, loves B

B{2} Falling in Love

Conflict{2}

A marries B

Index to Classification by Symbols

A, poor, loves B 1 a

(1) A waits for a long time and
-- HER obj
then B waits 1 b

(9) A marries B 2

(9) A marries B a second time Ia

(9) This entry has no Conflict id
`

func TestImport(t *testing.T) {
	d, rep, err := Import(strings.NewReader(xmlFixture), strings.NewReader(txtFixture))
	if err != nil {
		t.Fatal(err)
	}
	if rep.Conflicts != 3 || rep.Links != 5 {
		t.Errorf("report: %+v", rep)
	}
	c := d.Conflict("1a")
	if got := c.Parts[0].Text; got != "{A}, poor, loves {B}, and waits." {
		t.Errorf("part text: %q", got)
	}
	if got := c.Parts[1].Options; !reflect.DeepEqual(got, []string{"leave; or,", "stay."}) {
		t.Errorf("options: %q", got)
	}
	if got := c.Parts[1].Inline; len(got) != 1 || got[0][0].Ref != "2" {
		t.Errorf("inline: %v", got)
	}

	// A "choose" group gives one suggestion for each link.
	wantLead := []plotto.Suggestion{
		{{Ref: "1b"}},
		{{Ref: "2", Parts: []int{1, 2}, Option: 2, Change: []plotto.Change{{From: "B", To: "A"}}, Add: []string{"A-3"}, Remove: []string{"prison cell"}}},
	}
	if !reflect.DeepEqual(c.LeadUps, wantLead) {
		t.Errorf("lead-ups: %+v", c.LeadUps)
	}
	// An "include" group stays one compound suggestion.
	if len(c.CarryOns) != 1 || len(c.CarryOns[0]) != 2 {
		t.Errorf("carry-ons: %+v", c.CarryOns)
	}

	// The book text gives the B Clause of each Conflict.
	for id, want := range map[string]int{"1a": 1, "1b": 1, "2": 2} {
		if got := d.Conflict(id).BClause; got != want {
			t.Errorf("B clause of %s = %d, want %d", id, got, want)
		}
	}
	if got := d.BClause(1).Conflicts; !reflect.DeepEqual(got, []string{"1a", "1b"}) {
		t.Errorf("conflicts of B 1: %v", got)
	}

	// The Classification by Symbols gives the terminal Conflicts.
	for id, want := range map[string][]int{"1a": {9}, "1b": {1}, "2": {9}} {
		if got := d.Conflict(id).Terminal; !reflect.DeepEqual(got, want) {
			t.Errorf("terminal of %s = %v, want %v", id, got, want)
		}
	}
	if rep.TerminalLines != 4 || rep.TerminalAssigned != 3 || len(rep.TerminalUnmatched) != 1 {
		t.Errorf("terminal report: %+v", rep)
	}
}

func TestImportWithoutBook(t *testing.T) {
	d, _, err := Import(strings.NewReader(xmlFixture), nil)
	if err != nil {
		t.Fatal(err)
	}
	if c := d.Conflict("2"); c.BClause != 0 || c.Terminal != nil {
		t.Errorf("expected no book data, got %+v", c)
	}
}

func TestFixScan(t *testing.T) {
	for in, want := range map[string]string{"Ih": "1h", "lob": "10b", "Ic": "1c", "64S": "645", "364d": "364d"} {
		if got := fixScan(in); got != want {
			t.Errorf("fixScan(%q) = %q, want %q", in, got, want)
		}
	}
}
