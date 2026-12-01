package plotto

import (
	"math/rand/v2"
	"sort"
)

// Step is one move from a Conflict of the plot to the Conflicts that can
// stand next to it.
//
// A step of the book is a suggestion: one of the lead-ups or carry-ons that
// the book prints below the Conflict. A reverse step comes from the list of
// a different Conflict. The book often says that Y can follow X in the list
// of X, and does not say that X can precede Y in the list of Y. A reverse
// step reads the reference from the other end.
type Step struct {
	Links Suggestion
	// Reverse is true for a step that the book prints only at the other
	// Conflict.
	Reverse bool
	// back is the link of the other Conflict that points here.
	back Link
}

// Label writes the step in the notation of the book.
func (s Step) Label(d *Dataset) string { return s.Links.Label(d) }

// Last returns the id of the last Conflict of the step.
func (s Step) Last() string { return s.Links[len(s.Links)-1].Ref }

// revLink is a reference to a Conflict, seen from the Conflict that it
// points to.
type revLink struct {
	host *Conflict
	link Link
}

// indexReverse builds the reverse references.
//
// If X is the first Conflict of a carry-on of H, then H can stand before X.
// If X is the last Conflict of a lead-up of H, then H can stand after X.
func (d *Dataset) indexReverse() {
	d.revLead = map[string][]revLink{}
	d.revCarry = map[string][]revLink{}
	for _, h := range d.Conflicts {
		seen := map[string]bool{}
		carry := append([]Suggestion(nil), h.CarryOns...)
		for _, p := range h.Parts {
			carry = append(carry, p.Inline...)
		}
		for _, s := range carry {
			if l := s[0]; l.Ref != h.ID && !seen[l.Ref] {
				seen[l.Ref] = true
				d.revLead[l.Ref] = append(d.revLead[l.Ref], revLink{h, l})
			}
		}
		seen = map[string]bool{}
		for _, s := range h.LeadUps {
			if l := s[len(s)-1]; l.Ref != h.ID && !seen[l.Ref] {
				seen[l.Ref] = true
				d.revCarry[l.Ref] = append(d.revCarry[l.Ref], revLink{h, l})
			}
		}
	}
}

// Steps returns the moves from an entry in one direction: the suggestions
// of the book, and then the reverse steps when reverse is true. A reverse
// step to a Conflict that the book already suggests here is not in the
// list.
func (d *Dataset) Steps(e *Entry, k Kind, reverse bool) []Step {
	sugs := e.Suggestions(k)
	out := make([]Step, 0, len(sugs))
	have := map[string]bool{}
	for _, s := range sugs {
		out = append(out, Step{Links: s})
		for _, l := range s {
			have[l.Ref] = true
		}
	}
	if !reverse {
		return out
	}
	rev := d.revCarry
	if k == LeadUp {
		rev = d.revLead
	}
	for _, r := range rev[e.Conflict.ID] {
		if have[r.host.ID] {
			continue
		}
		out = append(out, Step{Links: Suggestion{{Ref: r.host.ID}}, Reverse: true, back: r.link})
	}
	return out
}

// Take makes the entries for a step from parent.
//
// For a step of the book, each link gives an entry as Follow does. For a
// reverse step, the changes of the link apply in the other direction: the
// link says how to change this Conflict to agree with the other one, so the
// other one gets the inverse changes.
func (d *Dataset) Take(parent *Entry, s Step, origin string) []Entry {
	if s.Reverse {
		e := Entry{Conflict: d.Conflict(s.Links[0].Ref), Origin: origin}
		// The inverse is a transposition where that is possible, for the
		// reason that Symmetric gives: "ch B to A" in the other direction
		// must not put A in the place of B in a Conflict that has both.
		e.Subst = NewSubst(s.back.Change).inverse().Symmetric()
		if parent != nil {
			e.Subst = e.Subst.Then(parent.Subst.Symmetric())
		}
		return []Entry{e}
	}
	es := make([]Entry, len(s.Links))
	for i, l := range s.Links {
		es[i] = d.Follow(parent, l, origin)
	}
	return es
}

// Walk makes the entries for a chain of steps that starts at from.
func (d *Dataset) Walk(from *Entry, steps []Step, origin string) []Entry {
	var out []Entry
	cur := from
	for _, s := range steps {
		es := d.Take(cur, s, origin)
		out = append(out, es...)
		cur = &out[len(out)-1]
	}
	return out
}

// inverse returns the changes of s in the other direction. A change of a
// phrase, or a change that puts two symbols on one, has no inverse and is
// not in the result.
func (s Subst) inverse() Subst {
	if len(s) == 0 {
		return nil
	}
	targets := map[string]int{}
	for _, to := range s {
		targets[to]++
	}
	out := Subst{}
	for from, to := range s {
		if isSymbol(from) && isSymbol(to) && targets[to] == 1 {
			out[to] = from
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Graph is the network of all Conflicts. An edge goes from a Conflict to a
// Conflict that can follow it.
type Graph struct {
	d       *Dataset
	reverse bool
	next    map[string][]string
	prev    map[string][]string
	toEnd   map[int]map[string]int
}

// Graph returns the network of the dataset. With reverse, the network has
// the reverse steps as well as the suggestions of the book.
func (d *Dataset) Graph(reverse bool) *Graph {
	i := 0
	if reverse {
		i = 1
	}
	if d.graphs[i] != nil {
		return d.graphs[i]
	}
	g := &Graph{d: d, reverse: reverse, next: map[string][]string{}, prev: map[string][]string{}, toEnd: map[int]map[string]int{}}
	for _, c := range d.Conflicts {
		e := NewEntry(c, "")
		seen := map[string]bool{c.ID: true}
		for _, s := range d.Steps(&e, CarryOn, reverse) {
			to := s.Last()
			if seen[to] {
				continue
			}
			seen[to] = true
			g.next[c.ID] = append(g.next[c.ID], to)
			g.prev[to] = append(g.prev[to], c.ID)
		}
	}
	d.graphs[i] = g
	return g
}

// distances returns the number of steps from each Conflict to the nearest
// target. A target has distance 0. A Conflict that reaches no target is not
// in the result.
func (g *Graph) distances(target func(id string) bool) map[string]int {
	dist := map[string]int{}
	var queue []string
	for _, c := range g.d.Conflicts {
		if target(c.ID) {
			dist[c.ID] = 0
			queue = append(queue, c.ID)
		}
	}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, v := range g.prev[u] {
			if _, ok := dist[v]; !ok {
				dist[v] = dist[u] + 1
				queue = append(queue, v)
			}
		}
	}
	return dist
}

// ToEnding returns the number of steps from a Conflict to the nearest
// terminal Conflict of C Clause c. It reports false when the C Clause has
// no list of terminal Conflicts, or when no chain of steps gets there.
func (g *Graph) ToEnding(c int, id string) (int, bool) {
	if len(g.d.byTerm[c]) == 0 {
		return 0, false
	}
	dist, ok := g.toEnd[c]
	if !ok {
		dist = g.distances(func(id string) bool { return g.d.byID[id].IsTerminalFor(c) })
		g.toEnd[c] = dist
	}
	n, ok := dist[id]
	return n, ok
}

// Path is a chain of steps from one Conflict to a target.
type Path struct {
	Steps []Step
}

// IDs returns the ids of the Conflicts of the path, in sequence.
func (p Path) IDs() []string {
	var out []string
	for _, s := range p.Steps {
		for _, l := range s.Links {
			out = append(out, l.Ref)
		}
	}
	return out
}

// Bridge finds chains of steps from an entry to a target Conflict.
//
// It returns the shortest chains first, and no more than max chains. The
// chains differ from each other as much as possible. A chain does not go
// through a Conflict for which avoid is true, so that a bridge does not use
// a Conflict of the plot a second time. The rng puts chains of the same
// value in a random sequence, so that a second call can give other chains.
func (g *Graph) Bridge(from *Entry, target, avoid func(id string) bool, max int, rng *rand.Rand) []Path {
	dist := g.distances(target)
	src := from.Conflict.ID
	// The chain has one step or more, also when the start is a target.
	need := -1
	for _, v := range g.next[src] {
		if dv, ok := dist[v]; ok && (target(v) || !avoid(v)) && (need < 0 || dv+1 < need) {
			need = dv + 1
		}
	}
	if need < 0 {
		return nil
	}
	const maxHops, maxFound = 9, 400
	var found []Path
	onPath := map[string]bool{src: true}
	var steps []Step
	var walk func(e *Entry, budget int)
	walk = func(e *Entry, budget int) {
		if len(found) >= maxFound {
			return
		}
		all := g.d.Steps(e, CarryOn, g.reverse)
		if rng != nil {
			rng.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
		}
		for _, s := range all {
			to := s.Last()
			dv, ok := dist[to]
			if !ok || dv > budget-1 || onPath[to] {
				continue
			}
			blocked := false
			for _, l := range s.Links {
				if l.Ref != to && (onPath[l.Ref] || avoid(l.Ref)) {
					blocked = true
				}
			}
			if blocked {
				continue
			}
			if target(to) {
				found = append(found, Path{Steps: append(append([]Step(nil), steps...), s)})
				continue
			}
			if avoid(to) {
				continue
			}
			next := g.d.Take(e, s, "")
			onPath[to] = true
			steps = append(steps, s)
			walk(&next[len(next)-1], budget-1)
			steps = steps[:len(steps)-1]
			delete(onPath, to)
		}
	}
	// Shortest chains first, then chains with one or two steps more.
	for slack := 0; slack <= 2 && len(found) < max && need+slack <= maxHops; slack++ {
		found = found[:0]
		walk(from, need+slack)
	}
	sort.SliceStable(found, func(i, j int) bool { return len(found[i].IDs()) < len(found[j].IDs()) })
	return diverse(found, max)
}

// diverse picks paths that share few Conflicts with each other. It keeps
// the sequence of the input: a shorter path comes first.
func diverse(paths []Path, max int) []Path {
	if len(paths) <= max {
		return paths
	}
	used := map[string]int{}
	picked := make([]bool, len(paths))
	var out []Path
	for len(out) < max {
		best, bestCost := -1, 0
		for i, p := range paths {
			if picked[i] {
				continue
			}
			ids := p.IDs()
			cost := len(ids) * 3
			for _, id := range ids {
				cost += used[id] * 4
			}
			if best < 0 || cost < bestCost {
				best, bestCost = i, cost
			}
		}
		if best < 0 {
			break
		}
		picked[best] = true
		for _, id := range paths[best].IDs() {
			used[id]++
		}
		out = append(out, paths[best])
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].IDs()) < len(out[j].IDs()) })
	return out
}
