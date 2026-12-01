package plotto

import (
	"fmt"
	"regexp"
	"strings"
)

// Question is a question about one beat of a plot. The book gives a
// situation in general words. A question asks the writer for the particular
// thing that the book leaves out.
type Question struct {
	// About is a short word for the cause of the question.
	About string
	Text  string
}

// roleQuestions has one question for each kind of character. %[1]s is the
// character. %[2]s, %[3]s, %[4]s and %[5]s are the pronoun: he, him, his
// and himself. %[6]s is the protagonist.
var roleQuestions = []struct {
	match func(sym string) bool
	about string
	text  string
}{
	{symIs("X"), "object", "What exactly is %[1]s? Who made it, who wants it, and what would its loss cost?"},
	{symNum("4"), "stranger", "%[1]s is a stranger here. Who is %[2]s in fact, and what did %[2]s want before this scene started?"},
	{symIs("AX", "BX"), "mystery", "What makes %[1]s a mystery to the others? What is the plain truth behind it?"},
	{symNum("5"), "crime", "What was the crime of %[1]s, exactly? Who was hurt by it?"},
	{symNum("8"), "function", "%[1]s is only a function in the book. Give %[3]s a trade, a habit and a reason to be in the room."},
	{symNum("6"), "law", "What does %[1]s want from this case: duty, ambition, or a private score?"},
	{symNum("9"), "power", "What power does %[1]s hold over %[6]s? What does %[1]s fear to lose?"},
	{symNum("7"), "below", "What does %[1]s see from below that the others miss?"},
	{symNum("3"), "rival", "What does %[1]s want that is reasonable from %[4]s own side?"},
	{symNum("2"), "friend", "What does this friendship cost %[1]s?"},
	{symIs("CH", "GCH-A", "GCH-B"), "child", "How old is %[1]s? How much of this does the child understand?"},
	{symRelative, "family", "What does %[1]s want for %[6]s, and what does %[2]s want for %[5]s?"},
}

func symIs(syms ...string) func(string) bool {
	return func(s string) bool {
		for _, x := range syms {
			if s == x {
				return true
			}
		}
		return false
	}
}

// symNum matches A-n and B-n.
func symNum(n string) func(string) bool {
	return func(s string) bool { return s == "A-"+n || s == "B-"+n }
}

// symRelative matches a relative of a protagonist, such as F-B.
func symRelative(s string) bool {
	i := strings.LastIndexByte(s, '-')
	return i > 0 && (s[i+1:] == "A" || s[i+1:] == "B") && s[:i] != "GCH"
}

// wordQuestions has one question for a word of the Conflict text.
var wordQuestions = []struct {
	re    *regexp.Regexp
	about string
	text  string
}{
	{regexp.MustCompile(`\bsecret`), "secret", "Who else knows the secret? What does it cost to keep it one more day?"},
	{regexp.MustCompile(`\b(pretend|disguis|masquerad|fictitious|imperson|assumes? the|poses? as)`), "pretence", "What small thing would end the pretence? Who is near enough to see it?"},
	{regexp.MustCompile(`\b(mistak|erroneous|believ|suppos|misunderst|deceiv|delusion)`), "error", "What does the reader know here that %[1]s does not know?"},
	{regexp.MustCompile(`\b(reveng|aveng|retaliat|grudge)`), "revenge", "What was the first injury? Is the revenge more than the injury?"},
	{regexp.MustCompile(`\b(rescu|saves?\b|deliver)`), "rescue", "What does the rescue put in debt? What does the rescuer want in return?"},
	{regexp.MustCompile(`\b(letter|message|telegram|document|will\b|papers?\b|note\b)`), "paper", "What are the exact words on the paper? Who reads them first?"},
	{regexp.MustCompile(`\b(wealth|money|poor|poverty|fortune|debt|rich|penniless|financ)`), "money", "How much money, in figures? What does that sum buy in this place?"},
	{regexp.MustCompile(`\b(promis|vow|oath|pledg|obligat)`), "promise", "What was promised, in the exact words? Who heard it?"},
	{regexp.MustCompile(`\b(dies?\b|death|kill|murder|suicide|dead\b)`), "death", "Who finds out about the death first? Who is glad of it?"},
	{regexp.MustCompile(`\b(accident|by chance|happens to|chance\b|coinciden|fate\b)`), "chance", "The book uses chance here. What choice of a character could cause this instead?"},
	{regexp.MustCompile(`\b(crime|steal|stole|thief|thiev|rob|embezzl|forg|smuggl|transgress)`), "wrong", "Who is harmed by the wrong? What would a fair person say in defence of it?"},
	{regexp.MustCompile(`\b(superstit|ghost|dream|psychic|occult|haunt|spirit|vision|hypno)`), "uncanny", "Is the uncanny thing real in this story? Who gains if the others believe it?"},
	{regexp.MustCompile(`\b(trap|scheme|plot\b|plots\b|stratagem|trick|conspir|craft|ruse)`), "scheme", "What are the steps of the scheme? Which step is most likely to fail?"},
	{regexp.MustCompile(`\b(marr|wedding|husband|wife|engag|betroth|elope)`), "marriage", "What does each of the two get from this marriage that is not love?"},
	{regexp.MustCompile(`\b(love|lover|sweetheart|infatuat)`), "love", "What does %[1]s see in the loved one that nobody else sees?"},
	{regexp.MustCompile(`\b(refus|reject|rebuff|spurn|denie|declin)`), "refusal", "What is the real reason for the refusal? What reason is given aloud?"},
	{regexp.MustCompile(`\b(forced|compel|must\b|constrain|necess|oblig)`), "pressure", "What happens if %[1]s does nothing at all?"},
	{regexp.MustCompile(`\b(discover|learns?\b|finds? out|reveal|disclos|confess)`), "discovery", "How does the fact come out: who says what, and who is in the room?"},
	{regexp.MustCompile(`\b(los[te]s?\b|disappear|vanish|missing|stolen)`), "loss", "Where is the lost thing in fact, at this moment?"},
	{regexp.MustCompile(`\b(mysterious|mystery|strange|peculiar|unusual|queer)`), "strange", "What is the plain cause of the strange thing? When will the reader learn it?"},
}

// themeQuestions has one question for each subgroup of the book.
var themeQuestions = map[string]string{
	"Love’s Beginning":     "What happens in the first minute that the two are together?",
	"Love’s Misadventures": "Which of the two could end the trouble with one true sentence? Why is it not said?",
	"Marriage Proposal":    "Where and when is the proposal made? What is wrong with the moment?",
	"Love’s Rejection":     "What does the rejected one do in the next hour?",
	"Marriage":             "What does the house of the two look like? Who else has a key?",
	"Misfortune":           "Is the misfortune only bad luck? What part of it did %[1]s make?",
	"Mistaken Judgment":    "What made the wrong judgment seem right at the time?",
	"Helpfulness":          "What does the help cost the helper? Is the help wanted?",
	"Deliverance":          "What is given up to get free?",
	"Idealism":             "What does the ideal cost the people near %[1]s?",
	"Obligation":           "To whom is the obligation owed? What happens if it is not paid?",
	"Necessity":            "What is the one thing that %[1]s will not do, even now?",
	"Chance":               "Chance decides here. How can the reader be made ready for it, so that it does not seem a trick?",
	"Personal Limitations": "When did %[1]s first learn of this limitation? Who taught it?",
	"Simulation":           "Who is the pretence for? Who would be hurt most by the truth?",
	"Craftiness":           "Who is the most clever person in this scene? Does that person know it?",
	"Transgression":        "Where exactly is the line that is crossed? Who drew it?",
	"Revenge":              "What would it take for the revenge to be let go?",
	"Mystery":              "What does the reader think is the answer at this point? Is the reader wrong?",
	"Revelation":           "Who is changed most by the revelation? Is it the person who expected to be?",
}

// Questions returns the questions about beat i of a plot (the first beat is
// 0). The most particular questions come first.
func (v View) Questions(p *Plot, i int) []Question {
	if i < 0 || i >= len(p.Entries) {
		return nil
	}
	e := &p.Entries[i]
	cast := e.Cast()
	hero := protagonistOf(cast)
	heroName := v.Name(hero)
	text := strings.ToLower(Plain(e.Segments()))

	var out []Question
	seen := map[string]bool{}
	// A key can have the form "about:symbol", so that two characters can
	// each get a question of one kind.
	add := func(key, format string, args ...any) {
		if seen[key] {
			return
		}
		seen[key] = true
		about, _, _ := strings.Cut(key, ":")
		out = append(out, Question{About: about, Text: fmt.Sprintf(format, args...)})
	}

	// The characters that the book leaves empty.
	n := 0
	for _, sym := range cast {
		for _, rq := range roleQuestions {
			if !rq.match(sym) {
				continue
			}
			if m := v.Cast[sym]; m.Note != "" && rq.about != "object" {
				break // The writer has said who this is.
			}
			pr := v.Pronoun(sym)
			add(rq.about, rq.text, v.Name(sym), pr.Subj, pr.Obj, pr.Poss, pr.Refl, heroName)
			n++
			break
		}
		if n == 3 {
			break
		}
	}

	// The characters that come and go.
	n = 0
	for _, sym := range cast {
		if sym == "X" {
			continue
		}
		beats := p.Beats(sym)
		pr := v.Pronoun(sym)
		name := v.Name(sym)
		first, last := beats[0]-1, beats[len(beats)-1]-1
		arrives := first == i && i > 0
		leaves := last == i && i < len(p.Entries)-1 && sym != hero
		before := len(out)
		switch {
		case n >= 2:
		case arrives && leaves:
			add("cameo:"+sym, "%s is in the plot for this beat only. What does %s want here, and what becomes of %s after it?", name, pr.Subj, pr.Obj)
		case arrives:
			add("arrival:"+sym, "%s comes into the plot here. Where was %s until now, and why does %s arrive at this moment?", name, pr.Subj, pr.Subj)
		case leaves:
			add("exit:"+sym, "%s is not in the plot after this beat. What becomes of %s?", name, pr.Obj)
		default:
			for j, b := range beats {
				if b-1 == i && j > 0 && beats[j-1] < b-1 {
					add("return:"+sym, "%s was last in beat %d. What did %s do in the time between?", name, beats[j-1], pr.Subj)
				}
			}
		}
		n += len(out) - before
		if m := v.Cast[sym]; m.Secret != "" {
			add("unmask:"+sym, "%s is %s in secret. Who in this scene knows it already? What almost shows it?", name, v.Name(m.Secret))
		}
	}

	// The words of the text.
	n = 0
	for _, wq := range wordQuestions {
		if n == 3 {
			break
		}
		if wq.re.MatchString(text) && !seen[wq.about] {
			if strings.Contains(wq.text, "%") {
				add(wq.about, wq.text, heroName)
			} else {
				add(wq.about, "%s", wq.text)
			}
			n++
		}
	}

	// The theme and the shape of the plot.
	c := e.Conflict
	if q, ok := themeQuestions[c.Subgroup]; ok {
		if strings.Contains(q, "%") {
			add("theme", q, heroName)
		} else {
			add("theme", "%s", q)
		}
	}
	if i > 0 {
		prev := p.Entries[i-1].Conflict.Subgroup
		switch {
		case prev != c.Subgroup:
			add("turn", "The plot turns from %s to %s. What single event makes the turn?", prev, c.Subgroup)
		case i > 1 && p.Entries[i-2].Conflict.Subgroup == prev:
			add("monotony", "Three beats in sequence are %s. What would change the key?", c.Subgroup)
		}
	}
	if len(e.Add) > 0 {
		add("add", "The book says to add %s here. How does %s come into this situation?", strings.Join(e.Add, " and "), strings.Join(e.Add, " and "))
	}
	if len(e.Remove) > 0 {
		add("eliminate", "The book says to remove %s here. What takes its place?", strings.Join(e.Remove, " and "))
	}
	if e.OptionCount() > 0 && e.Option == 0 {
		add("option", "The book gives alternatives here. Which one costs %s the most?", heroName)
	}
	switch {
	case i == 0 && len(p.Entries) > 1:
		add("opening", "Why does the story start here, and not one day before?")
	case i == len(p.Entries)-1 && i > 0 && v.D != nil:
		cc := v.D.CClause(p.Masterplot.C)
		if c.IsTerminalFor(p.Masterplot.C) {
			add("ending", "This is the ending. What does %s know or lack now that the first beat did not show?", heroName)
		} else if cc != nil && len(v.D.byTerm[cc.Number]) > 0 {
			add("ending", "The Masterplot ends: “%s” This beat does not get there. What must still happen?", cc.Text)
		}
	}
	if e.Note == "" {
		add("yours", "What is your own version of this situation: who, where, and what is at stake?")
	}
	return out
}

// protagonistOf returns the protagonist among the symbols of a beat: A, or
// B when A is not there, or the first symbol.
func protagonistOf(cast []string) string {
	for _, want := range []string{"A", "B"} {
		for _, s := range cast {
			if s == want {
				return s
			}
		}
	}
	if len(cast) > 0 {
		return cast[0]
	}
	return "A"
}
