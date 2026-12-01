package plotto_test

import (
	"math/rand/v2"
	"testing"

	"github.com/chazu/plotteau/data"
	"github.com/chazu/plotteau/internal/plotto"
)

// TestBookGraph checks the network of the book itself.
func TestBookGraph(t *testing.T) {
	d, err := data.Load()
	if err != nil {
		t.Fatal(err)
	}
	book, both := d.Graph(false), d.Graph(true)
	if d.Graph(true) != both {
		t.Error("the dataset should keep its graph")
	}
	// The reverse links add steps and never make an ending more distant.
	more, total := 0, 0
	for _, c := range d.Conflicts {
		e := plotto.NewEntry(c, "")
		for _, k := range []plotto.Kind{plotto.LeadUp, plotto.CarryOn} {
			plain, rev := d.Steps(&e, k, false), d.Steps(&e, k, true)
			total += len(plain)
			more += len(rev) - len(plain)
			for i, s := range rev {
				if s.Reverse != (i >= len(plain)) {
					t.Fatalf("%s: the steps of the book come first", c.ID)
				}
				if got := d.Take(&e, s, ""); len(got) != len(s.Links) || got[len(got)-1].Conflict.ID != s.Last() {
					t.Fatalf("%s: step %s gives %d entries", c.ID, s.Label(d), len(got))
				}
			}
		}
		for _, cl := range []int{1, 7} {
			n, ok := book.ToEnding(cl, c.ID)
			m, ok2 := both.ToEnding(cl, c.ID)
			if ok && (!ok2 || m > n) {
				t.Fatalf("%s to C %d: %d with the book, %d with reverse links", c.ID, cl, n, m)
			}
			if c.IsTerminalFor(cl) && (!ok || n != 0) {
				t.Fatalf("%s is an ending of C %d: distance %d", c.ID, cl, n)
			}
		}
	}
	if more < total/3 {
		t.Errorf("the reverse links add %d steps to %d: too few", more, total)
	}
	// C 15 is "meets any fate": it has no list of endings.
	if _, ok := both.ToEnding(15, "1a"); ok {
		t.Error("C 15 has no terminal Conflicts")
	}
}

// TestBookBridge finds chains in the book and checks each step of each chain.
func TestBookBridge(t *testing.T) {
	d, err := data.Load()
	if err != nil {
		t.Fatal(err)
	}
	g := d.Graph(true)
	rng := rand.New(rand.NewPCG(3, 4))
	from := plotto.NewEntry(d.Conflict("1173"), "")
	avoid := func(id string) bool { return id == "2b" }
	for _, target := range []func(string) bool{
		func(id string) bool { return id == "1461a" },
		func(id string) bool { return d.Conflict(id).IsTerminalFor(2) },
	} {
		paths := g.Bridge(&from, target, avoid, 8, rng)
		if len(paths) < 2 {
			t.Fatalf("%d chains from 1173", len(paths))
		}
		for i, p := range paths {
			ids := p.IDs()
			if !target(ids[len(ids)-1]) {
				t.Errorf("chain %v does not end at the target", ids)
			}
			if i > 0 && len(ids) < len(paths[i-1].IDs()) {
				t.Errorf("chain %v is shorter than the chain before it", ids)
			}
			seen := map[string]bool{"1173": true}
			cur := from
			for _, s := range p.Steps {
				// Each step is a step that the network offers at that place.
				found := false
				for _, o := range d.Steps(&cur, plotto.CarryOn, true) {
					if o.Label(d) == s.Label(d) && o.Reverse == s.Reverse {
						found = true
					}
				}
				if !found {
					t.Errorf("chain %v: %s is not a step from %s", ids, s.Label(d), cur.Conflict.ID)
				}
				es := d.Take(&cur, s, "")
				cur = es[len(es)-1]
				for _, e := range es {
					if seen[e.Conflict.ID] || avoid(e.Conflict.ID) {
						t.Errorf("chain %v uses %s a second time, or does not avoid it", ids, e.Conflict.ID)
					}
					seen[e.Conflict.ID] = true
				}
			}
		}
	}
}

// TestBookIdeas runs the questions, the unmask search and the likeness
// search on plots of the book. A wrong index makes them panic.
func TestBookIdeas(t *testing.T) {
	d, err := data.Load()
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(5, 6))
	asked := 0
	for i := 0; i < 60; i++ {
		p := plotto.Generate(d, plotto.RandomMasterplot(d, rng), 6, rng)
		proj := &plotto.Project{Plots: []*plotto.Plot{p}, Cast: map[string]plotto.Member{"A": {Name: "Mara", Pronouns: "they"}, "B": {Pronouns: "he"}}}
		v := proj.View(d)
		for j := range p.Entries {
			qs := v.Questions(p, j)
			if len(qs) < 2 {
				t.Errorf("beat %s has %d questions", p.Entries[j].Conflict.ID, len(qs))
			}
			asked += len(qs)
			_ = v.Text(&p.Entries[j])
		}
		for _, u := range d.Unmasks(p) {
			if u.Mask == u.Face || len(u.MaskBeats) == 0 {
				t.Errorf("unmask %+v", u)
			}
		}
		_ = proj.Markdown(d, v)
	}
	if asked < 60*6*3 {
		t.Errorf("%d questions for 360 beats: too few", asked)
	}
	like := d.Similar(d.Conflict("1173"), 10)
	if len(like) != 10 || like[0].Score < like[9].Score {
		t.Fatalf("Conflicts like 1173: %+v", like)
	}
	for _, m := range like {
		if m.Conflict.ID == "1173" {
			t.Error("a Conflict is not like itself")
		}
	}
}
