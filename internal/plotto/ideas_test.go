package plotto

import (
	"bytes"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

// entryOf makes an entry for a text that is not in the dataset.
func entryOf(text string, options ...string) *Entry {
	return &Entry{Conflict: &Conflict{ID: "t", Parts: []Part{{Text: text, Options: options}}}}
}

func TestPronouns(t *testing.T) {
	d := testData(t)
	const text = "{A} learns that he is poor. He discovers that {B} loves him, and he gives her his ring; she keeps it for herself."
	view := func(cast map[string]Member) View { return View{D: d, Cast: cast, Names: true, Pronouns: true} }

	cases := []struct {
		name string
		cast map[string]Member
		want string
	}{
		{"the book", nil, "A learns that he is poor. He discovers that B loves him, and he gives her his ring; she keeps it for herself."},
		{"she", map[string]Member{"A": {Name: "Mara", Pronouns: "she"}},
			"Mara learns that she is poor. She discovers that B loves her, and she gives her her ring; she keeps it for herself."},
		{"they", map[string]Member{"A": {Pronouns: "they"}},
			"A learns that they are poor. They discover that B loves them, and they give her their ring; she keeps it for herself."},
		{"he for B", map[string]Member{"B": {Name: "Sam", Pronouns: "he"}},
			"A learns that he is poor. He discovers that Sam loves him, and he gives him his ring; he keeps it for himself."},
	}
	for _, c := range cases {
		if got := view(c.cast).Text(entryOf(text)); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}

	// A symbol change gives a character the sex of the new symbol. The
	// father of B goes with B.
	e := entryOf("{B} asks {F-B}, her father, for help. He refuses her.")
	e.Subst = Subst{"B": "A"}
	if got, want := view(nil).Text(e), "A asks F-A, his father, for help. He refuses him."; got != want {
		t.Errorf("after ch B to A: %q, want %q", got, want)
	}
	// With the option off, the text is the text of the book.
	if got := (View{D: d}).Text(e); got != "A asks F-A, her father, for help. He refuses her." {
		t.Errorf("pronouns off: %q", got)
	}

	// "him" is the character that is not the subject, and the pronouns
	// after it stay with that character.
	e = entryOf("{A}, threatening {A-3} with arrest, forces him to return money that he stole.")
	she := map[string]Member{"A": {Pronouns: "she"}}
	if got := view(she).Text(e); !strings.Contains(got, "forces him to return money that he stole") {
		t.Errorf("object pronoun: %q", got)
	}
	// "he or she" is about nobody in particular. An option is part of the text.
	e = entryOf("{A} and {B} do not know what he or she is to", "do with his money ; or,", "say to her.")
	e.Option = 1
	if got := view(she).Text(e); got != "A and B do not know what he or she is to do with her money." {
		t.Errorf("generic pronoun and option: %q", got)
	}
}

func TestPluralVerb(t *testing.T) {
	for in, want := range map[string]string{
		"is": "are", "has": "have", "discovers": "discover", "marries": "marry", "wishes": "wish",
		"confesses": "confess", "loses": "lose", "always": "always", "does": "do", "goes": "go",
	} {
		if got := pluralVerb(in); got != want {
			t.Errorf("pluralVerb(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMember(t *testing.T) {
	cases := map[string]Member{
		"Mara":                          {Name: "Mara"},
		"Mara, she":                     {Name: "Mara", Pronouns: "she"},
		"Mara, a customs clerk":         {Name: "Mara", Note: "a customs clerk"},
		"Sam , They, a pilot, of ships": {Name: "Sam", Pronouns: "they", Note: "a pilot, of ships"},
	}
	for in, want := range cases {
		got := ParseMember(in)
		if got != want {
			t.Errorf("ParseMember(%q) = %+v, want %+v", in, got, want)
		}
		if again := ParseMember(got.String()); again != want {
			t.Errorf("round trip of %q: %+v", in, again)
		}
	}
	d := testData(t)
	v := View{D: d, Cast: map[string]Member{"A-3": {Name: "Henri"}}, Names: true}
	if got := v.Describe("A-3"); got != "Henri (A-3, male rival or enemy of A)" {
		t.Errorf("describe: %q", got)
	}
	if got := v.Pronoun("F-B").Refl + " " + v.Pronoun("X").Poss; got != "himself their" {
		t.Errorf("pronouns: %q", got)
	}
}

func testProject(d *Dataset) *Project {
	p := NewProject()
	p.Title = "The Ferry"
	p.Synopsis = "A short synopsis."
	p.Setting = Setting{Era: "a plague year", Trade: "a ferry pilot"}
	p.SetMember("A", Member{Name: "Mara", Pronouns: "she", Note: "a clerk"})
	p.SetMember("A-3", Member{Secret: "F-B"})
	pl := p.Plot()
	pl.Masterplot = Masterplot{A: 1, B: 1, C: 2}
	first := NewEntry(d.Conflict("10"), "B clause 1")
	first.Note = "Mara counts the takings.\nShe is short by a week's pay."
	pl.Entries = []Entry{first, d.Follow(&first, d.Conflict("10").CarryOns[1][0], "carry-on of 10")}
	return p
}

func TestProjectFile(t *testing.T) {
	d := testData(t)
	p := testProject(d)
	fork := p.Fork()
	fork.Entries[1].Parts = []int{1}
	fork.Insert(2, NewEntry(d.Conflict("30"), "search"))
	if p.Active != 1 || fork.Name != "branch 2" || len(p.Plots[0].Entries) != 2 {
		t.Fatalf("fork: active %d, name %q, main has %d", p.Active, fork.Name, len(p.Plots[0].Entries))
	}
	if got := p.Shared(0); got != 2 {
		t.Errorf("the branches share %d beats, want 2", got)
	}

	var buf bytes.Buffer
	if err := p.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := LoadProject(bytes.NewReader(buf.Bytes()), d)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != p.Title || got.Synopsis != p.Synopsis || got.Setting != p.Setting || got.Active != 1 || !reflect.DeepEqual(got.Cast, p.Cast) {
		t.Errorf("project after load: %+v", got)
	}
	v := p.View(d)
	if a, b := got.Outline(d, v), p.Outline(d, v); a != b {
		t.Errorf("outline after load:\n%s\nwant:\n%s", a, b)
	}
	e := got.Plots[0].Entries[1]
	if e.Conflict.ID != "40" || e.Subst["A"] != "A-3" || e.Origin != "carry-on of 10" || got.Plots[0].Entries[0].Note != p.Plots[0].Entries[0].Note {
		t.Errorf("entry after load: %+v", e)
	}

	if !p.DropBranch(1) || p.Active != 0 || len(p.Plots) != 1 || p.DropBranch(0) {
		t.Errorf("drop branch: active %d, %d plots", p.Active, len(p.Plots))
	}
	for _, bad := range []string{`{}`, `{"format":"plotteau-project","branches":[]}`,
		`{"format":"plotteau-project","branches":[{"name":"x","masterplot":[1,1,1],"beats":[{"conflict":"999"}]}]}`,
		`{"format":"plotteau-project","branches":[{"name":"x","masterplot":[9,1,1],"beats":[]}]}`} {
		if _, err := LoadProject(strings.NewReader(bad), d); err == nil {
			t.Errorf("LoadProject(%s) should fail", bad)
		}
	}
}

func TestProjectMarkdown(t *testing.T) {
	d := testData(t)
	p := testProject(d)
	md := p.Markdown(d, p.View(d))
	for _, want := range []string{
		"# The Ferry", "## Synopsis\n\nA short synopsis.", "- Era: a plague year", "- Trade: a ferry pilot",
		// The note leads, and the text of the book follows as a quotation.
		"1. Mara counts the takings.\n\n   She is short by a week's pay.\n\n   > **10.** Mara, poor, loves B. Mara pretends to be rich.",
		"2. **40 ch A to A-3.** A-3 loses his wife to A-3.",
		"- Mara (A, male protagonist), she: a clerk",
		"- A-3 (male rival or enemy of A) [secretly F-B (father of B)]",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
	brief := p.Brief(d, p.View(d))
	for _, want := range []string{"Title: The Ferry", "Era: a plague year", "1. [Beginning] Mara, poor, loves B.", "Writer's version: Mara counts the takings. She is short"} {
		if !strings.Contains(brief, want) {
			t.Errorf("brief lacks %q:\n%s", want, brief)
		}
	}
}

func TestReverseSteps(t *testing.T) {
	d := testData(t)
	// 10 names 20 as a lead-up, with "ch B to A". The list of 20 does not
	// name 10. A reverse step reads the link from the side of 20.
	e20 := NewEntry(d.Conflict("20"), "")
	if n := len(d.Steps(&e20, CarryOn, false)); n != 1 {
		t.Fatalf("20 has %d carry-ons in the book, want 1", n)
	}
	steps := d.Steps(&e20, CarryOn, true)
	if len(steps) != 2 || !steps[1].Reverse || steps[1].Last() != "10" {
		t.Fatalf("steps of 20: %+v", steps)
	}
	// The change of the link applies in the other direction, as a
	// transposition: B of 20 is A of 10.
	got := d.Take(&e20, steps[1], "reverse")
	if len(got) != 1 || got[0].Text() != "B, poor, loves A. B pretends to be rich." {
		t.Errorf("reverse step: %q", got[0].Text())
	}
	// 10 names 40 as a carry-on, so 10 is a reverse lead-up of 40. 20 is
	// one as well.
	e40 := NewEntry(d.Conflict("40"), "")
	var ids []string
	for _, s := range d.Steps(&e40, LeadUp, true) {
		if !s.Reverse {
			t.Errorf("40 has no lead-up in the book: %+v", s)
		}
		ids = append(ids, s.Last())
	}
	if strings.Join(ids, " ") != "10 20" {
		t.Errorf("reverse lead-ups of 40: %v", ids)
	}
	// A Conflict that the book already suggests is not a reverse step too.
	e10 := NewEntry(d.Conflict("10"), "")
	for _, s := range d.Steps(&e10, LeadUp, true) {
		if s.Reverse {
			t.Errorf("10 has 20 as a lead-up in the book: %+v", s)
		}
	}
}

func TestGraphAndBridge(t *testing.T) {
	d := testData(t)
	never := func(string) bool { return false }
	is := func(want string) func(string) bool { return func(id string) bool { return id == want } }

	// With the book only: 10 → 40 and 10 → (30; 20) → 40. 40 ends C 1.
	g := d.Graph(false)
	if n, ok := g.ToEnding(1, "10"); !ok || n != 1 {
		t.Errorf("10 to an ending of C 1: %d %v", n, ok)
	}
	if n, ok := g.ToEnding(1, "40"); !ok || n != 0 {
		t.Errorf("40 is an ending of C 1: %d %v", n, ok)
	}
	if _, ok := g.ToEnding(1, "30"); ok {
		t.Error("30 has no carry-on, so it does not get to an ending")
	}
	e10 := NewEntry(d.Conflict("10"), "")
	paths := g.Bridge(&e10, is("40"), never, 5, nil)
	var got []string
	for _, p := range paths {
		got = append(got, strings.Join(p.IDs(), ">"))
	}
	if strings.Join(got, " ") != "40 40 30>20>40" {
		t.Errorf("bridges from 10 to 40: %v", got)
	}
	// A bridge does not go through a Conflict to avoid.
	if paths := g.Bridge(&e10, is("40"), is("20"), 5, nil); len(paths) != 2 {
		t.Errorf("bridges that avoid 20: %d", len(paths))
	}
	// The changes of each link apply along the chain.
	es := d.Walk(&e10, paths[2].Steps, "bridge")
	if len(es) != 3 || es[2].Text() != "B loses his wife to A-3." || es[1].Label() != "20 *-**" {
		t.Errorf("walk: %q / %q", es[1].Label(), es[2].Text())
	}
	// With reverse links, 20 → 10 exists.
	e20 := NewEntry(d.Conflict("20"), "")
	if paths := d.Graph(false).Bridge(&e20, is("10"), never, 5, nil); len(paths) != 0 {
		t.Errorf("the book has no chain from 20 to 10: %v", paths)
	}
	if paths := d.Graph(true).Bridge(&e20, is("10"), never, 5, nil); len(paths) == 0 || !paths[0].Steps[0].Reverse {
		t.Errorf("with reverse links, 20 → 10: %v", paths)
	}
}

func TestQuestions(t *testing.T) {
	d := testData(t)
	p := testProject(d)
	pl := p.Plot()
	pl.Entries = append(pl.Entries, NewEntry(d.Conflict("20"), ""), NewEntry(d.Conflict("40"), ""))
	v := p.View(d)
	about := func(i int) map[string]string {
		m := map[string]string{}
		for _, q := range v.Questions(pl, i) {
			m[q.About] += q.Text + " "
		}
		return m
	}
	q := about(0)
	if q["money"] == "" || q["pretence"] == "" || q["opening"] == "" || q["yours"] != "" {
		t.Errorf("beat 1: %v", q)
	}
	if !strings.Contains(q["love"], "Mara") {
		t.Errorf("a question uses the name of the cast: %q", q["love"])
	}
	q = about(1)
	if !strings.Contains(q["rival"], "A-3") || !strings.Contains(q["unmask"], "A-3 is F-B in secret") || q["turn"] == "" || q["yours"] == "" {
		t.Errorf("beat 2: %v", q)
	}
	q = about(2)
	if !strings.Contains(q["family"], "What does F-B want for B, and what does he want for himself?") ||
		!strings.Contains(q["cameo"], "F-B is in the plot for this beat only") || !strings.Contains(q["return"], "B was last in beat 1") {
		t.Errorf("beat 3: %v", q)
	}
	q = about(3)
	if !strings.Contains(q["return"], "Mara was last in beat 1. What did she do") || !strings.Contains(q["ending"], "does not get there") {
		t.Errorf("beat 4: %v", q)
	}
	pl.Masterplot.C = 1
	if q = about(3); !strings.Contains(q["ending"], "This is the ending") {
		t.Errorf("an ending: %v", q)
	}
	if v.Questions(pl, 9) != nil {
		t.Error("no questions for a beat that is not there")
	}
}

func TestUnmaskAndPointOfView(t *testing.T) {
	d := testData(t)
	pl := &Plot{Entries: []Entry{NewEntry(d.Conflict("40"), ""), NewEntry(d.Conflict("20"), "")}}
	us := d.Unmasks(pl)
	if len(us) == 0 || us[0].Mask != "A-3" || us[0].Face != "F-B" || !reflect.DeepEqual(us[0].MaskBeats, []int{1}) || !reflect.DeepEqual(us[0].FaceBeats, []int{2}) {
		t.Fatalf("unmasks: %+v", us)
	}
	for _, u := range us {
		if (u.Mask == "A" && u.Face == "A-3") || (u.Mask == "A-3" && u.Face == "A") {
			t.Errorf("A and A-3 are in one beat: %+v", u)
		}
		if u.Face == "B" || u.Mask == "B" {
			t.Errorf("B is a woman, and the others are men: %+v", u)
		}
	}
	if got := d.PointOfView("A-3"); !reflect.DeepEqual(got, Subst{"A-3": "A", "A": "A-3"}) {
		t.Errorf("point of view of A-3: %v", got)
	}
	if got := d.PointOfView("B"); !reflect.DeepEqual(got, Subst{"A": "B", "B": "A"}) || d.PointOfView("A") != nil {
		t.Errorf("point of view of B: %v", got)
	}
	if got := pl.Beats("A-3"); !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("beats of A-3: %v", got)
	}
}

func TestSetting(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	s := DealSetting(rng)
	if len(s.Lines()) != 4 || s.Empty() {
		t.Fatalf("a card has four lines: %+v", s)
	}
	for i := range SettingFields {
		old := s.Field(i)
		s.Redeal(rng, i)
		if s.Field(i) == old || s.Field(i) == "" {
			t.Errorf("%s did not change", SettingFields[i])
		}
	}
	s = Setting{}
	s.SetField(1, "a border town")
	if got := s.Lines(); len(got) != 1 || got[0] != [2]string{"Place", "a border town"} {
		t.Errorf("lines: %v", got)
	}
}

func TestSimilar(t *testing.T) {
	d := testData(t)
	d.Conflicts = append(d.Conflicts,
		&Conflict{ID: "50", Parts: []Part{{Text: "{B}, poor, pretends that she is rich."}}},
		&Conflict{ID: "60", Parts: []Part{{Text: "{A} sails a ship to a far island."}}})
	if err := d.Index(); err != nil {
		t.Fatal(err)
	}
	got := d.Similar(d.Conflict("10"), 3)
	if len(got) == 0 || got[0].Conflict.ID != "50" {
		t.Fatalf("the Conflict most like 10: %+v", got)
	}
	for _, m := range got {
		if m.Conflict.ID == "10" || m.Conflict.ID == "60" {
			t.Errorf("%s is not like 10", m.Conflict.ID)
		}
	}
	if stem("rescues") != stem("rescued") || stem("marries") != "marry" {
		t.Errorf("stem: %q %q %q", stem("rescues"), stem("rescued"), stem("marries"))
	}
}
