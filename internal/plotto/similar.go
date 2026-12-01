package plotto

import (
	"math"
	"sort"
	"strings"
)

// simIndex holds one weighted word vector for each Conflict.
type simIndex struct {
	vecs map[string]map[string]float64
}

// stopWords are words that say nothing about the subject of a Conflict.
var stopWords = wordSet(`the and that with for his her him she who whom are was were has had have not
	but from this which into its their they them will would been being than then when what where
	while because also only very more most some any all one two out off upon over under about
	after before himself herself does did can could should may might must shall there here such
	other others each both own same too thus through seeks seek order becomes become finds find
	makes make made`)

// stem removes the common endings of a word, so that "rescues" and
// "rescued" count as one word.
func stem(w string) string {
	for _, suf := range []string{"ingly", "edly", "ing", "ies", "ed", "es", "ly", "s"} {
		if len(w) > len(suf)+3 && strings.HasSuffix(w, suf) {
			w = w[:len(w)-len(suf)]
			if suf == "ies" {
				w += "y"
			}
			break
		}
	}
	return strings.TrimSuffix(w, "e")
}

// words returns the stemmed words of a Conflict. The character symbols are
// not words: two Conflicts are not alike because both have A and B.
func conflictWords(c *Conflict) []string {
	var b strings.Builder
	add := func(text string) {
		for _, seg := range ParseText(text) {
			if !seg.Symbol {
				b.WriteString(seg.Text)
				b.WriteByte(' ')
			}
		}
	}
	for _, p := range c.Parts {
		add(p.Text)
		for _, o := range p.Options {
			add(o)
		}
	}
	fields := strings.FieldsFunc(strings.ToLower(b.String()), func(r rune) bool {
		return !(r >= 'a' && r <= 'z')
	})
	out := fields[:0]
	for _, w := range fields {
		if len(w) < 3 || stopWords[w] {
			continue
		}
		out = append(out, stem(w))
	}
	return out
}

func (d *Dataset) similarity() *simIndex {
	d.simOnce.Do(func() {
		df := map[string]int{}
		tfs := make(map[string]map[string]float64, len(d.Conflicts))
		for _, c := range d.Conflicts {
			tf := map[string]float64{}
			for _, w := range conflictWords(c) {
				tf[w]++
			}
			for w := range tf {
				df[w]++
			}
			tfs[c.ID] = tf
		}
		n := float64(len(d.Conflicts))
		for _, tf := range tfs {
			norm := 0.0
			for w, f := range tf {
				// A word that is in a few Conflicts tells more than a word
				// that is in many.
				v := (1 + math.Log(f)) * math.Log(n/float64(df[w]))
				tf[w] = v
				norm += v * v
			}
			if norm > 0 {
				norm = math.Sqrt(norm)
				for w := range tf {
					tf[w] /= norm
				}
			}
		}
		d.sim = &simIndex{vecs: tfs}
	})
	return d.sim
}

// Similar finds the Conflicts whose text is most like the text of c. It
// compares the words and gives rare words more weight. The book does not
// have to link the Conflicts, so this is a way out of the references of the
// book. Score is the likeness in parts of a thousand.
func (d *Dataset) Similar(c *Conflict, max int) []Match {
	idx := d.similarity()
	a := idx.vecs[c.ID]
	var out []Match
	for _, o := range d.Conflicts {
		if o == c {
			continue
		}
		b := idx.vecs[o.ID]
		if len(b) < len(a) {
			a, b = b, a
		}
		dot := 0.0
		for w, x := range a {
			dot += x * b[w]
		}
		a = idx.vecs[c.ID]
		if dot > 0.05 {
			out = append(out, Match{Conflict: o, Score: int(dot * 1000)})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > max {
		out = out[:max]
	}
	return out
}
