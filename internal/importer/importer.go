// Package importer builds the plotteau dataset from two upstream sources.
//
// The first source is the plottoxml edition of Plotto. It holds the
// characters, the Clauses and the Conflicts with their links.
//
// The second source is the plain text of the book from the garykac/plotto
// project. It holds two things that the XML does not have: the B Clause of
// each Conflict, and the terminal Conflicts of each C Clause.
package importer

import (
	"bufio"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/chazu/plotteau/internal/plotto"
)

// Report counts what the importer found and what it could not use.
type Report struct {
	Conflicts         int
	Links             int
	BClauseAssigned   int
	TerminalLines     int
	TerminalAssigned  int
	TerminalUnmatched []string
}

type xmlPlotto struct {
	Characters []struct {
		Designation string `xml:"designation,attr"`
		Sex         string `xml:"sex,attr"`
		Text        string `xml:",chardata"`
	} `xml:"characters>character"`
	Subjects   []xmlClause   `xml:"subjects>subject"`
	Predicates []xmlClause   `xml:"predicates>predicate"`
	Outcomes   []xmlClause   `xml:"outcomes>outcome"`
	Conflicts  []xmlConflict `xml:"conflicts>conflict"`
}

type xmlClause struct {
	Number      int      `xml:"number,attr"`
	Description markText `xml:"description"`
}

type xmlConflict struct {
	ID          string `xml:"id,attr"`
	Category    string `xml:"category,attr"`
	Subcategory string `xml:"subcategory,attr"`
	Parts       []struct {
		Description markText   `xml:"description"`
		Options     []markText `xml:"option"`
		Includes    []xmlGroup `xml:"includes>group"`
	} `xml:"permutations>permutation"`
	LeadUps  []xmlGroup `xml:"lead-ups>group"`
	CarryOns []xmlGroup `xml:"carry-ons>group"`
}

type xmlGroup struct {
	Mode  string    `xml:"mode,attr"`
	Links []xmlLink `xml:"conflict-link"`
}

type xmlLink struct {
	Ref          string `xml:"ref,attr"`
	Permutations string `xml:"permutations,attr"`
	Option       int    `xml:"option,attr"`
	Transforms   []struct {
		From string `xml:"from,attr"`
		To   string `xml:"to,attr"`
	} `xml:"transform"`
	Add    []string `xml:"add"`
	Remove []string `xml:"remove"`
}

// markText is XML mixed content. Each character-link element becomes a
// symbol in braces.
type markText string

func (t *markText) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var b strings.Builder
	for {
		tok, err := d.Token()
		if err != nil {
			return err
		}
		switch tok := tok.(type) {
		case xml.CharData:
			b.Write(tok)
		case xml.StartElement:
			if tok.Name.Local != "character-link" {
				return fmt.Errorf("unexpected element <%s> in text", tok.Name.Local)
			}
			ref := ""
			for _, a := range tok.Attr {
				if a.Name.Local == "ref" {
					ref = a.Value
				}
			}
			b.WriteString("{" + ref + "}")
			if err := d.Skip(); err != nil {
				return err
			}
		case xml.EndElement:
			*t = markText(cleanText(b.String()))
			return nil
		}
	}
}

var (
	spaceRun       = regexp.MustCompile(`\s+`)
	spaceBeforePun = regexp.MustCompile(`\s+([,.;:])`)
)

// cleanText makes whitespace regular. The source has a space before some
// punctuation where an inline reference was removed.
func cleanText(s string) string {
	s = spaceRun.ReplaceAllString(strings.TrimSpace(s), " ")
	return spaceBeforePun.ReplaceAllString(s, "$1")
}

// Import reads the two sources and returns the dataset.
func Import(xmlSrc, txtSrc io.Reader) (*plotto.Dataset, *Report, error) {
	var x xmlPlotto
	if err := xml.NewDecoder(xmlSrc).Decode(&x); err != nil {
		return nil, nil, fmt.Errorf("decode plotto xml: %w", err)
	}
	rep := &Report{}
	d := &plotto.Dataset{Meta: plotto.Meta{Title: "Plotto, by William Wallace Cook (1928)"}}

	for _, c := range x.Characters {
		d.Characters = append(d.Characters, plotto.Character{
			Symbol: c.Designation, Sex: c.Sex, Description: cleanText(c.Text),
		})
	}
	for _, s := range x.Subjects {
		d.AClauses = append(d.AClauses, plotto.Clause{Number: s.Number, Text: string(s.Description)})
	}
	for _, p := range x.Predicates {
		d.BClauses = append(d.BClauses, plotto.BClause{Number: p.Number, Text: string(p.Description)})
	}
	for _, o := range x.Outcomes {
		d.CClauses = append(d.CClauses, plotto.Clause{Number: o.Number, Text: string(o.Description)})
	}

	for _, xc := range x.Conflicts {
		c := &plotto.Conflict{ID: xc.ID, Group: xc.Category, Subgroup: xc.Subcategory}
		for _, xp := range xc.Parts {
			p := plotto.Part{Text: string(xp.Description)}
			for _, o := range xp.Options {
				p.Options = append(p.Options, string(o))
			}
			p.Inline = suggestions(xp.Includes, rep)
			c.Parts = append(c.Parts, p)
		}
		c.LeadUps = suggestions(xc.LeadUps, rep)
		c.CarryOns = suggestions(xc.CarryOns, rep)
		d.Conflicts = append(d.Conflicts, c)
	}
	rep.Conflicts = len(d.Conflicts)

	if txtSrc != nil {
		if err := mergeBook(d, txtSrc, rep); err != nil {
			return nil, nil, err
		}
	}
	if err := d.Index(); err != nil {
		return nil, nil, err
	}
	return d, rep, nil
}

// suggestions converts link groups. A "choose" group offers alternatives, so
// each link becomes its own suggestion. An "include" group is a compound
// suggestion, so its links stay together.
func suggestions(groups []xmlGroup, rep *Report) []plotto.Suggestion {
	var out []plotto.Suggestion
	for _, g := range groups {
		var links []plotto.Link
		for _, xl := range g.Links {
			l := plotto.Link{Ref: xl.Ref, Option: xl.Option}
			for _, f := range strings.Fields(xl.Permutations) {
				if n, err := strconv.Atoi(f); err == nil {
					l.Parts = append(l.Parts, n)
				}
			}
			for _, t := range xl.Transforms {
				l.Change = append(l.Change, plotto.Change{From: t.From, To: t.To})
			}
			for _, a := range xl.Add {
				l.Add = append(l.Add, cleanText(a))
			}
			for _, r := range xl.Remove {
				l.Remove = append(l.Remove, cleanText(r))
			}
			links = append(links, l)
			rep.Links++
		}
		if g.Mode == "include" {
			out = append(out, plotto.Suggestion(links))
			continue
		}
		for _, l := range links {
			out = append(out, plotto.Suggestion{l})
		}
	}
	return out
}

var (
	bHeader        = regexp.MustCompile(`^B\{(\d+)\}`)
	conflictHeader = regexp.MustCompile(`^Conflict\{(\d+)\}`)
	terminalStart  = regexp.MustCompile(`^\((\d+)\),?\s`)
	// The Conflict id is the last thing in a classification entry. The scan
	// of the book sometimes puts a space before the letter ("71 a").
	trailingID = regexp.MustCompile(`(\d+)\s?([a-z])?\.?$`)
)

// fixScan corrects the common scan errors in a Conflict id. The last letter
// of an id stays a letter.
func fixScan(tok string) string {
	if tok == "" {
		return tok
	}
	r := []rune(tok)
	end := len(r)
	if last := r[end-1]; last >= 'a' && last <= 'z' && end > 1 {
		end--
	}
	for i := 0; i < end; i++ {
		switch r[i] {
		case 'I', 'l', 'i':
			r[i] = '1'
		case 'O', 'o':
			r[i] = '0'
		case 'S':
			r[i] = '5'
		}
	}
	return string(r)
}

// mergeBook reads the book text. It gives each Conflict its B Clause, and it
// marks the terminal Conflicts of each C Clause.
func mergeBook(d *plotto.Dataset, txt io.Reader, rep *Report) error {
	byNumber := map[int][]*plotto.Conflict{}
	byID := map[string]*plotto.Conflict{}
	for _, c := range d.Conflicts {
		n := plotto.Number(c.ID)
		byNumber[n] = append(byNumber[n], c)
		byID[c.ID] = c
	}

	var lines []string
	sc := bufio.NewScanner(txt)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("read book text: %w", err)
	}

	// Pass 1: the Conflict section. A "B{n}" header gives the B Clause of
	// each Conflict that follows it.
	current, classification := 0, -1
	members := map[int][]string{}
	for i, line := range lines {
		if m := bHeader.FindStringSubmatch(line); m != nil {
			current, _ = strconv.Atoi(m[1])
			continue
		}
		if m := conflictHeader.FindStringSubmatch(line); m != nil && current != 0 {
			n, _ := strconv.Atoi(m[1])
			for _, c := range byNumber[n] {
				c.BClause = current
				members[current] = append(members[current], c.ID)
				rep.BClauseAssigned++
			}
			continue
		}
		if strings.HasPrefix(line, "Index to Classification by Symbols") {
			classification = i
			break
		}
	}
	for i := range d.BClauses {
		d.BClauses[i].Conflicts = members[d.BClauses[i].Number]
	}
	if classification < 0 {
		return nil
	}

	// Pass 2: the Classification by Symbols. A paragraph that starts with a
	// number in parentheses is a terminal Conflict for that C Clause. The
	// paragraph ends with the Conflict id.
	terminal := map[string]map[int]bool{}
	for i := classification; i < len(lines); i++ {
		m := terminalStart.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		clause, _ := strconv.Atoi(m[1])
		if d.CClause(clause) == nil {
			continue
		}
		rep.TerminalLines++
		// Find the last line of the paragraph.
		last := i
		for j := i + 1; j < len(lines) && j < i+8; j++ {
			l := strings.TrimSpace(lines[j])
			if l == "" || terminalStart.MatchString(l) {
				break
			}
			if strings.HasPrefix(l, "-- ") {
				continue
			}
			last = j
		}
		tail := strings.TrimRight(strings.TrimSpace(lines[last]), " .")
		id := ""
		if im := trailingID.FindStringSubmatch(tail); im != nil {
			id = im[1] + im[2]
		}
		if _, ok := byID[id]; !ok {
			// The scan of the book reads some digits as letters ("Ih" for "1h").
			if f := strings.Fields(tail); len(f) > 0 {
				if fixed := fixScan(f[len(f)-1]); byID[fixed] != nil {
					id = fixed
				}
			}
		}
		var targets []*plotto.Conflict
		if c, ok := byID[id]; ok {
			targets = []*plotto.Conflict{c}
		}
		if len(targets) == 0 {
			rep.TerminalUnmatched = append(rep.TerminalUnmatched, strings.TrimSpace(lines[last]))
			continue
		}
		for _, c := range targets {
			if terminal[c.ID] == nil {
				terminal[c.ID] = map[int]bool{}
			}
			terminal[c.ID][clause] = true
		}
		rep.TerminalAssigned++
	}
	for id, set := range terminal {
		c := byID[id]
		for n := range set {
			c.Terminal = append(c.Terminal, n)
		}
		sort.Ints(c.Terminal)
	}
	return nil
}
