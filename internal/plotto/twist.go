package plotto

import (
	"sort"
	"strings"
)

// Unmask is a suggestion for a twist: two characters of the plot are one
// person. Mask is the character as the reader first sees it. Face is the
// person that the character turns out to be.
type Unmask struct {
	Mask, Face string
	// MaskBeats and FaceBeats are the beats where each one appears. FaceBeats
	// is empty for a person who is not in the plot yet.
	MaskBeats, FaceBeats []int
	Score                int
}

// maskWeight tells how well a character can hide a second identity. A
// stranger hides one easily. A father does not.
func maskWeight(sym string) int {
	switch {
	case symNum("4")(sym), sym == "AX", sym == "BX":
		return 5
	case symNum("8")(sym), symNum("5")(sym):
		return 4
	case symNum("6")(sym), symNum("9")(sym):
		return 3
	case symNum("7")(sym), symNum("3")(sym):
		return 2
	case symNum("2")(sym), sym == "A", sym == "B":
		return 1
	}
	return 0
}

// faceWeight tells how much it matters when a character is unmasked as this
// person. The nearer the person is to a protagonist, the more it matters.
func faceWeight(sym string) int {
	switch {
	case symRelative(sym):
		return 4
	case symNum("2")(sym), symNum("3")(sym), sym == "A", sym == "B":
		return 3
	case symNum("9")(sym), symNum("5")(sym):
		return 2
	}
	return 1
}

// offStageFaces are the persons that can be behind a mask and are not in
// the plot.
var offStageFaces = []string{
	"F-A", "F-B", "M-A", "M-B", "BR-A", "BR-B", "SR-A", "SR-B", "SN-A", "SN-B", "D-A", "D-B",
	"U-A", "U-B", "AU-A", "AU-B", "A-2", "A-3", "B-2", "B-3",
}

// Unmasks finds pairs of characters that can be one person: they have the
// same sex in the book, and no beat of the plot has both. The best
// suggestions come first.
func (d *Dataset) Unmasks(p *Plot) []Unmask {
	beats := map[string][]int{}
	var cast []string
	for _, s := range p.Cast() {
		ch := d.Character(s)
		if ch == nil || ch.Sex == "none" {
			continue
		}
		cast = append(cast, s)
		beats[s] = p.Beats(s)
	}
	sameSex := func(a, b string) bool {
		x, y := d.Character(a), d.Character(b)
		return x != nil && y != nil && (x.Sex == y.Sex || x.Sex == "any" || y.Sex == "any")
	}
	together := func(a, b string) bool {
		for _, x := range beats[a] {
			for _, y := range beats[b] {
				if x == y {
					return true
				}
			}
		}
		return false
	}
	var out []Unmask
	for i, a := range cast {
		for _, b := range cast[i+1:] {
			if !sameSex(a, b) || together(a, b) {
				continue
			}
			mask, face := a, b
			if maskWeight(b) > maskWeight(a) {
				mask, face = b, a
			}
			if maskWeight(mask) < 2 {
				continue
			}
			out = append(out, Unmask{
				Mask: mask, Face: face, MaskBeats: beats[mask], FaceBeats: beats[face],
				Score: maskWeight(mask) + faceWeight(face) + 2,
			})
		}
	}
	// A mask can also hide a person who is not in the plot yet.
	inPlot := map[string]bool{}
	for _, s := range cast {
		inPlot[s] = true
	}
	for _, mask := range cast {
		if maskWeight(mask) < 3 {
			continue
		}
		for _, face := range offStageFaces {
			// A relative of B is of interest only when B is in the plot.
			who := face[strings.LastIndexByte(face, '-')+1:]
			if inPlot[face] || !sameSex(mask, face) || (symRelative(face) && !inPlot[who]) {
				continue
			}
			out = append(out, Unmask{Mask: mask, Face: face, MaskBeats: beats[mask], Score: maskWeight(mask) + faceWeight(face)})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > 24 {
		out = out[:24]
	}
	return out
}

// Protagonist returns the protagonist of the same sex as a character: A for
// a male character, B for a female character.
func (d *Dataset) Protagonist(sym string) string {
	if ch := d.Character(sym); ch != nil && ch.Sex == "female" {
		return "B"
	}
	return "A"
}

// PointOfView returns the changes that put a character in the place of the
// protagonist: a transposition of the character and A or B. B takes the
// place of A. It returns nil for A.
func (d *Dataset) PointOfView(sym string) Subst {
	switch sym {
	case "A":
		return nil
	case "B":
		return Subst{"A": "B", "B": "A"}
	}
	hero := d.Protagonist(sym)
	return Subst{sym: hero, hero: sym}
}
