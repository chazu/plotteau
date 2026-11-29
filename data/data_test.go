package data

import (
	"testing"

	"github.com/chazu/plotteau/internal/plotto"
)

// TestEmbeddedData checks the embedded dataset against facts from the book.
func TestEmbeddedData(t *testing.T) {
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if a, b, c := len(d.AClauses), len(d.BClauses), len(d.CClauses); a != 15 || b != 62 || c != 15 {
		t.Fatalf("clauses: %d A, %d B, %d C", a, b, c)
	}
	if n := len(d.Conflicts); n != 1852 {
		t.Fatalf("conflicts: %d", n)
	}
	for _, c := range d.Conflicts {
		if c.BClause == 0 {
			t.Fatalf("conflict %s has no B clause", c.ID)
		}
	}

	// The worked example in the introduction: Masterplot A 11, B 49, C 2.
	// B 49 leads to the group that starts with Conflict 1173.
	if first := d.ConflictsFor(49)[0]; first.ID != "1173" {
		t.Fatalf("first conflict of B 49 = %s", first.ID)
	}
	c := d.Conflict("1173")
	labels := map[string]bool{}
	for _, s := range c.LeadUps {
		labels[s.Label(d)] = true
	}
	if !labels["1187; 2f"] || !labels["2b"] {
		t.Errorf("lead-ups of 1173: %v", labels)
	}

	// The example continues with 1461a, with A changed to B, and then the
	// third part of 358. In the Conflict pages, 2e holds this carry-on.
	main := plotto.NewEntry(d.Conflict("2e"), "")
	var found bool
	for _, s := range main.Suggestions(plotto.CarryOn) {
		if s.Label(d) != "1461a ch A to B; 358 **-***" {
			continue
		}
		found = true
		e := d.Follow(&main, s[0], "")
		want := "B fights a hard battle with his conscience; he finds it a losing battle, and makes an important revelation in order that he may achieve peace of mind."
		if got := e.Text(); got != want {
			t.Errorf("1461a ch A to B:\n got %q\nwant %q", got, want)
		}
	}
	if !found {
		t.Error("2e lacks the carry-on 1461a ch A to B; 358 **-***")
	}

	// "364d exemplifies C Clause (9)."
	if !d.Conflict("364d").IsTerminalFor(9) {
		t.Error("364d should be terminal for C 9")
	}
	// B 62 is "any sort of complication": all Conflicts.
	if n := len(d.ConflictsFor(62)); n != 1852 {
		t.Errorf("B 62 gives %d conflicts", n)
	}
}
