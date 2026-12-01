package plotto

import (
	"regexp"
	"strings"
)

// Member is one character of the cast of a project. The key of the cast is
// the character symbol.
type Member struct {
	// Name takes the place of the symbol in the text.
	Name string `json:"name,omitempty"`
	// Pronouns is "he", "she" or "they". Empty follows the symbol.
	Pronouns string `json:"pronouns,omitempty"`
	// Note says who the character is, in the words of the writer.
	Note string `json:"note,omitempty"`
	// Secret is the symbol of the character that this one turns out to be.
	Secret string `json:"secret,omitempty"`
}

// Empty reports whether the member holds no information.
func (m Member) Empty() bool { return m == Member{} }

// ParseMember reads "Name, pronouns, note". The pronouns and the note are
// optional: "Marguerite", "Marguerite, she", "Marguerite, a customs clerk".
func ParseMember(input string) Member {
	fields := strings.SplitN(input, ",", 3)
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}
	m := Member{Name: fields[0]}
	rest := fields[1:]
	if len(rest) > 0 {
		if p := pronounWord(rest[0]); p != "" {
			m.Pronouns = p
			rest = rest[1:]
		}
	}
	m.Note = strings.Join(rest, ", ")
	return m
}

// String writes the member in the form that ParseMember reads.
func (m Member) String() string {
	parts := []string{m.Name}
	if m.Pronouns != "" {
		parts = append(parts, m.Pronouns)
	}
	if m.Note != "" {
		parts = append(parts, m.Note)
	}
	return strings.Join(parts, ", ")
}

func pronounWord(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "he", "he/him", "him", "m", "male":
		return "he"
	case "she", "she/her", "her", "f", "female":
		return "she"
	case "they", "they/them", "them", "x", "nb":
		return "they"
	}
	return ""
}

// View writes Conflict text for a reader: it can put the names of the cast
// in the place of the symbols, and it can correct the pronouns of a
// character whose sex is not the sex of the book.
type View struct {
	D    *Dataset
	Cast map[string]Member
	// Names puts the name of a cast member in the place of the symbol.
	Names bool
	// Pronouns corrects "he" and "she" after a symbol change or for a cast
	// member with pronouns of their own.
	Pronouns bool
}

// Segments returns the text of an entry.
func (v View) Segments(e *Entry) []Segment { return e.segments(&v) }

// PartSegments returns the text of part n of an entry.
func (v View) PartSegments(e *Entry, n int) []Segment { return e.partSegments(n, &v) }

// Text returns the text of an entry as a plain string.
func (v View) Text(e *Entry) string { return Plain(v.Segments(e)) }

// Name returns the name of a character, or the symbol when the character
// has no name.
func (v View) Name(sym string) string {
	if v.Names {
		if m, ok := v.Cast[sym]; ok && m.Name != "" {
			return m.Name
		}
	}
	return sym
}

// Describe returns the name or symbol with the role of the book, for
// example "Henri (A-3, male rival or enemy of A)".
func (v View) Describe(sym string) string {
	desc := ""
	if v.D != nil {
		if ch := v.D.Character(sym); ch != nil {
			desc = ch.Description
		}
	}
	name := v.Name(sym)
	switch {
	case name != sym && desc != "":
		return name + " (" + sym + ", " + desc + ")"
	case name != sym:
		return name + " (" + sym + ")"
	case desc != "":
		return sym + " (" + desc + ")"
	}
	return sym
}

func (v View) named(segs []Segment) []Segment {
	out := make([]Segment, len(segs))
	for i, s := range segs {
		if s.Symbol {
			s.Text = v.Name(s.Text)
		}
		out[i] = s
	}
	return out
}

// gender returns "he", "she" or "they" for a character as the view shows
// it, and "" for a symbol with no sex in the book and no pronouns in the
// cast.
func (v View) gender(sym string) string {
	if m, ok := v.Cast[sym]; ok && m.Pronouns != "" {
		return m.Pronouns
	}
	return v.bookGender(sym)
}

// bookGender returns the sex that the text of the book gives a symbol.
func (v View) bookGender(sym string) string {
	if v.D == nil {
		return ""
	}
	if ch := v.D.Character(sym); ch != nil {
		switch ch.Sex {
		case "male":
			return "he"
		case "female":
			return "she"
		}
	}
	return ""
}

// Pronoun holds the forms of a personal pronoun.
type Pronoun struct {
	Subj, Obj, Poss, Refl string
}

var pronounForms = map[string]Pronoun{
	"he":   {"he", "him", "his", "himself"},
	"she":  {"she", "her", "her", "herself"},
	"they": {"they", "them", "their", "themself"},
}

// Pronoun returns the pronoun of a character. A symbol with no sex gets
// "they".
func (v View) Pronoun(sym string) Pronoun {
	if p, ok := pronounForms[v.gender(sym)]; ok {
		return p
	}
	return pronounForms["they"]
}

// pronounFixer rewrites the pronouns of Conflict text. The text of the book
// agrees with the symbols of the book: "he" is a male symbol. The fixer
// finds the symbol that a pronoun refers to, and changes the pronoun when
// the character that the reader sees has a different pronoun.
//
// The rules for the referent are rules of thumb:
//
//   - "he", "his" and "himself" refer to the subject of the sentence, which
//     is the first symbol of the sentence, when the subject has that sex.
//   - "him" refers to the last symbol of that sex that is not the subject.
//   - After "him" refers to a character, the next pronouns of the sentence
//     refer to the same character.
//   - In other cases, a pronoun refers to the last symbol of its sex, or to
//     the next one when there is none before it.
//
// The fixer does not change nouns such as "wife" or "man".
type pronounFixer struct {
	v       *View
	e       *Entry
	subject string            // the first symbol of the sentence
	last    map[string]string // book gender -> the last symbol of that gender
	other   map[string]string // book gender -> the last symbol that is not the subject
	focus   map[string]string // book gender -> the referent of an object pronoun of this sentence
}

func (v *View) fixer(e *Entry) *pronounFixer {
	return &pronounFixer{v: v, e: e, last: map[string]string{}, other: map[string]string{}, focus: map[string]string{}}
}

// prime reads text that comes before the text to rewrite.
func (f *pronounFixer) prime(segs []Segment) { f.scan(segs, false) }

func (f *pronounFixer) rewrite(segs []Segment) []Segment { return f.scan(segs, true) }

func (f *pronounFixer) symbol(sym string) {
	g := f.v.bookGender(sym)
	if f.subject == "" {
		f.subject = sym
	} else if sym != f.subject && g != "" {
		f.other[g] = sym
	}
	if g != "" {
		f.last[g] = sym
	}
}

func (f *pronounFixer) endSentence() {
	f.subject = ""
	f.other = map[string]string{}
	f.focus = map[string]string{}
}

// referent returns the symbol that a pronoun refers to.
func (f *pronounFixer) referent(word, g string, rest []Segment) string {
	subjectFits := f.subject != "" && f.v.bookGender(f.subject) == g
	object := word == "him" || word == "her"
	switch {
	case f.focus[g] != "":
		return f.focus[g]
	case object && f.other[g] != "":
		f.focus[g] = f.other[g]
		return f.other[g]
	case subjectFits:
		return f.subject
	case f.last[g] != "":
		return f.last[g]
	}
	return nextOfGender(f.v, rest, g)
}

// tokenRE finds a pronoun or the end of a sentence.
var tokenRE = regexp.MustCompile(`(?i)\b(he|him|his|himself|she|her|hers|herself)\b|[.;](?:[”"’')]*\s|[”"’')]*$)`)

var (
	genericAfter  = regexp.MustCompile(`(?i)^ or (he|him|his|she|her|hers)\b`)
	genericBefore = regexp.MustCompile(`(?i)\b(he|him|his|she|her|hers) or $`)
)

var pronounGender = map[string]string{
	"he": "he", "him": "he", "his": "he", "himself": "he",
	"she": "she", "her": "she", "hers": "she", "herself": "she",
}

func (f *pronounFixer) scan(segs []Segment, rewrite bool) []Segment {
	out := make([]Segment, 0, len(segs))
	for i, s := range segs {
		if s.Symbol {
			f.symbol(s.Text)
			out = append(out, s)
			continue
		}
		atEnd := i == len(segs)-1
		text := s.Text
		var b strings.Builder
		pos := 0
		for _, loc := range tokenRE.FindAllStringSubmatchIndex(text, -1) {
			if loc[2] < 0 {
				f.endSentence()
				continue
			}
			if loc[0] < pos || !rewrite {
				continue
			}
			word := text[loc[0]:loc[1]]
			lower := strings.ToLower(word)
			from := pronounGender[lower]
			after := text[loc[1]:]
			// "he or she" is about no character in particular.
			if genericAfter.MatchString(after) || genericBefore.MatchString(text[:loc[0]]) {
				continue
			}
			// "her" before a noun is a possessive, not an object.
			if lower == "her" && possessiveBefore(after) {
				lower = "her's"
			}
			to := ""
			if ref := f.referent(lower, from, segs[i+1:]); ref != "" {
				to = f.v.gender(f.e.Subst.Lookup(ref))
			}
			if to == "" || to == from {
				continue
			}
			repl := swapPronoun(strings.TrimSuffix(lower, "'s"), to, after, atEnd)
			b.WriteString(text[pos:loc[0]])
			b.WriteString(matchCase(word, repl))
			pos = loc[1]
			// "he is" becomes "they are".
			if to == "they" && repl == "they" {
				if m := verbAfterRE.FindStringSubmatchIndex(after); m != nil {
					b.WriteString(after[:m[2]])
					b.WriteString(pluralVerb(after[m[2]:m[3]]))
					pos = loc[1] + m[3]
				}
			}
		}
		b.WriteString(text[pos:])
		out = append(out, Segment{Text: b.String()})
	}
	return out
}

func nextOfGender(v *View, segs []Segment, g string) string {
	for _, s := range segs {
		if s.Symbol && v.bookGender(s.Text) == g {
			return s.Text
		}
	}
	return ""
}

var (
	verbAfterRE = regexp.MustCompile(`^ ([a-z]+)\b`)
	nextWordRE  = regexp.MustCompile(`^\s+([A-Za-z’']+)`)
)

// objectFollowers are the words that come after "her" as an object and not
// after "her" as a possessive: "gives her the letter", "her father".
var objectFollowers = wordSet(`a an the to and or but in on at for with from by as that who whom
	when if because is was into of not so until while before after about through against away up
	out off back down over again also than which where how why what this these those his their
	some any no all`)

func wordSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

// possessiveBefore reports whether a pronoun with this text after it is a
// possessive. A possessive has a noun after it. An object has a function
// word, a punctuation mark or a symbol after it.
func possessiveBefore(after string) bool {
	m := nextWordRE.FindStringSubmatch(after)
	return m != nil && !objectFollowers[strings.ToLower(m[1])]
}

// swapPronoun returns the form of pronoun "to" that takes the place of
// word. The text after the word tells a possessive from an object.
func swapPronoun(word, to, after string, atEnd bool) string {
	possessive := possessiveBefore(after)
	p := pronounForms[to]
	switch word {
	case "he", "she":
		return p.Subj
	case "him":
		return p.Obj
	case "himself", "herself":
		return p.Refl
	case "hers":
		return independent(to)
	case "his":
		if !possessive && (strings.TrimSpace(after) != "" || atEnd) {
			return independent(to)
		}
		return p.Poss
	case "her":
		if possessive {
			return p.Poss
		}
		return p.Obj
	}
	return word
}

// independent returns the possessive pronoun that stands alone: "a friend
// of hers".
func independent(g string) string {
	switch g {
	case "he":
		return "his"
	case "she":
		return "hers"
	}
	return "theirs"
}

func matchCase(like, s string) string {
	if like != "" && like[0] >= 'A' && like[0] <= 'Z' && s != "" {
		return strings.ToUpper(s[:1]) + s[1:]
	}
	return s
}

var irregularPlural = map[string]string{
	"is": "are", "was": "were", "has": "have", "does": "do", "goes": "go",
}

// notVerbs are words in "s" that can come after "he" and are not verbs.
var notVerbs = wordSet(`always thus nevertheless nonetheless perhaps unless sometimes afterwards
	besides across this his its less as us plus towards upstairs downstairs`)

// pluralVerb changes a verb from the form for "he" to the form for "they":
// "discovers" becomes "discover".
func pluralVerb(w string) string {
	if p, ok := irregularPlural[w]; ok {
		return p
	}
	switch {
	case notVerbs[w] || len(w) < 3 || !strings.HasSuffix(w, "s") || strings.HasSuffix(w, "ss"):
		return w
	case strings.HasSuffix(w, "ies"):
		return w[:len(w)-3] + "y"
	case strings.HasSuffix(w, "sses"), strings.HasSuffix(w, "shes"), strings.HasSuffix(w, "ches"),
		strings.HasSuffix(w, "xes"), strings.HasSuffix(w, "zzes"):
		return w[:len(w)-2]
	}
	return w[:len(w)-1]
}
