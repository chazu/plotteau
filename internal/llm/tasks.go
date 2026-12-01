package llm

import (
	"fmt"
	"strings"
)

// Task is a kind of help that the writer can ask for.
type Task int

// The tasks.
const (
	// Versions gives three particular versions of one beat.
	Versions Task = iota
	// Rewrite gives one beat in plain modern words, with the names.
	Rewrite
	// Questions asks about one beat.
	Questions
	// Between says what can happen from one beat to the next.
	Between
	// Synopsis gives the whole plot in one paragraph.
	Synopsis
)

// TaskInfo describes a task for a menu.
type TaskInfo struct {
	Task Task
	Name string
	Desc string
	// List is true when the answer is a list of separate items.
	List bool
}

// Tasks lists the tasks in the sequence of the menu.
var Tasks = []TaskInfo{
	{Versions, "Three concrete versions", "Three different ways for this beat to happen in your setting, with your cast.", true},
	{Rewrite, "Modernize this beat", "The situation of the book in plain words of today, with the names of your cast.", false},
	{Questions, "Ask me five questions", "Questions about this beat that only this plot can raise.", true},
	{Between, "Bridge to the next beat", "Three ways to get from this beat to the next one.", true},
	{Synopsis, "Synopsis of the whole plot", "One paragraph for the whole plot. It follows your notes where you have them.", false},
}

// Context is what the model gets to know about the plot.
type Context struct {
	// Brief is the project in plain text: Masterplot, setting, cast, beats.
	Brief string
	// Beat is the number of the selected beat. The first beat is 1.
	Beat int
	// Last reports whether the selected beat is the last beat of the plot.
	Last bool
}

// system tells the model what the tool is, who reads the answer and what
// makes an answer useful. The model writes for a small terminal panel.
const system = `You are helping a fiction writer who builds a plot with Plotto, the 1928 book by William Wallace Cook. Plotto holds about 1,800 numbered situations. It states each one in general, dated words and uses symbols for the characters: A is the protagonist, B is the second protagonist, A-2 is a friend, A-3 is a rival, A-4 is a stranger, A-5 is a criminal, F-B is the father of B, X is an object, and so on. A plot is a sequence of these situations, called beats. Cook's own advice is not to use a situation as written, but to take it as a prompt for a particular version from the writer's own experience.

The writer is at that step now. You get the plot so far: the Masterplot (a one-sentence summary), the setting if the writer chose one, the cast with any names and notes, and each beat. A beat can have a "Writer's version", which is the writer's own decision about what happens there.

Your job is to give the writer raw material to take or leave. What makes material useful here:
- It is particular. Name the object, the place, the sum of money, the sentence that someone says. A general statement is what the writer already has from the book.
- It fits what the writer has decided. The writer's versions, the names, the notes on the cast and the setting are facts of this story. The text of the book is only a loose prompt, and its 1928 melodrama, its attitudes and its plot conveniences do not need to survive.
- It uses the names of the cast where they have names, and the symbol where they do not.
- It is short. The answer shows in a panel of a terminal, so each item is two to four sentences of plain prose with no formatting, no headings and no lead-in.`

// Build makes the request for a task.
func Build(t Task, c Context) Request {
	var ask string
	list := false
	switch t {
	case Versions:
		list = true
		ask = fmt.Sprintf("Give three versions of beat %d. Each version is a different decision about what literally happens in the scene, not the same event in other words. Make them differ in kind: for example one quiet, one public, one that turns on an object.", c.Beat)
	case Rewrite:
		ask = fmt.Sprintf("Rewrite beat %d as one paragraph in plain words of today. Keep the event of the book, put it in the setting of this plot and use the names of the cast. If the beat has a writer's version, follow it.", c.Beat)
	case Questions:
		list = true
		ask = fmt.Sprintf("Ask five questions about beat %d that the writer has not answered yet. Each question must be about this plot in particular: it refers to its people, its setting or its earlier beats, and a sentence or two can answer it. Ask about motive, about what a character knows, about cost, and about the physical facts of the scene. One question for each item.", c.Beat)
	case Between:
		list = true
		if c.Last {
			ask = fmt.Sprintf("Beat %d is the last beat of the plot so far. Give three different things that can happen next and that follow from the beats before. Each one should go toward the ending that the Masterplot names.", c.Beat)
		} else {
			ask = fmt.Sprintf("Beat %d and beat %d follow each other in the plot, but the book does not say how the first leads to the second. Give three different links: what happens between the two beats that makes the second one follow from the first. A link is a cause, not only a passage of time.", c.Beat, c.Beat+1)
		}
	case Synopsis:
		ask = "Write a synopsis of the whole plot as one paragraph of 120 to 180 words, in the present tense. Where a beat has a writer's version, the synopsis follows it and not the book. Make the cause that links each beat to the next one clear."
	}
	var b strings.Builder
	b.WriteString("Here is the plot so far.\n\n<plot>\n")
	b.WriteString(strings.TrimSpace(c.Brief))
	b.WriteString("\n</plot>\n\n")
	b.WriteString(ask)
	return Request{System: system, Prompt: b.String(), List: list}
}
