package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/chazu/plotteau/internal/llm"
)

// The stages of the assistant panel.
const (
	assistMenu = iota
	assistWorking
	assistResult
	assistFailed
)

// assistPanel sends the plot to the assistant and shows the answer.
type assistPanel struct {
	beat   int
	stage  int
	menu   listState
	task   llm.TaskInfo
	reply  llm.Reply
	err    error
	list   listState
	scroll int
	cancel context.CancelFunc
	run    int
}

func (a *App) assistantOn() bool { return a.opts.Assistant && a.Assistant != nil }

func (a *App) openAssist() {
	switch {
	case a.current() == nil:
		a.fail("the plot is empty")
	case !a.opts.Assistant:
		a.fail("the assistant is off: O shows the options")
	case a.Assistant == nil:
		a.fail("this plotteau has no assistant")
	default:
		a.open(&assistPanel{beat: a.lists[colPlot].sel})
	}
}

// background runs work away from the interface. The work returns a
// function that applies its result. That function runs when the interface
// is ready for it, so it can change the App.
func (a *App) background(work func() func()) {
	if a.Inline {
		work()()
		return
	}
	a.busy++
	go func() {
		done := work()
		a.async <- func() {
			a.busy--
			done()
		}
	}()
}

// Async gives the results of background work. The caller runs each
// function and draws the screen again.
func (a *App) Async() <-chan func() { return a.async }

// Busy reports whether background work is in progress.
func (a *App) Busy() bool { return a.busy > 0 }

// Tick moves the progress mark one step.
func (a *App) Tick() { a.spin++ }

func (ap *assistPanel) start(a *App) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	ap.cancel, ap.stage = cancel, assistWorking
	ap.run++
	run := ap.run
	req := llm.Build(ap.task.Task, llm.Context{
		Brief: a.proj.Brief(a.d, a.View()),
		Beat:  ap.beat + 1,
		Last:  ap.beat == len(a.plot.Entries)-1,
	})
	asst := a.Assistant
	a.background(func() func() {
		reply, err := asst.Complete(ctx, req)
		return func() {
			cancel()
			if ap.run != run || ap.stage != assistWorking {
				return // The user stopped this request.
			}
			ap.reply, ap.err = reply, err
			ap.list, ap.scroll = listState{}, 0
			ap.stage = assistResult
			if err != nil {
				ap.stage = assistFailed
			}
		}
	})
}

// take puts the chosen answer where it belongs.
func (ap *assistPanel) take(a *App) {
	text := ap.reply.Text
	if ap.task.List {
		text = ap.reply.Items[ap.list.sel]
	}
	switch ap.task.Task {
	case llm.Questions:
		a.lists[colPlot].sel = ap.beat
		a.editNote(text)
	case llm.Synopsis:
		a.snapshot()
		a.proj.Synopsis = text
		a.overlay, a.panel = overlayNone, nil
		a.say("the synopsis is in the project: w writes it to the Markdown file")
	default:
		a.snapshot()
		e := &a.plot.Entries[ap.beat]
		if e.Note != "" {
			e.Note += "\n"
		}
		e.Note += text
		a.overlay, a.panel = overlayNone, nil
		a.say("added to your note of beat %d: i changes it", ap.beat+1)
	}
}

func (ap *assistPanel) key(a *App, key, text string) {
	switch ap.stage {
	case assistMenu:
		if moveKey(key, &ap.menu, len(llm.Tasks)) {
			return
		}
		switch key {
		case "esc", "p":
			a.closeOverlay()
		case "enter":
			ap.task = llm.Tasks[ap.menu.sel]
			ap.start(a)
		}
	case assistWorking:
		if key == "esc" {
			ap.cancel()
			ap.stage = assistMenu
		}
	case assistFailed:
		switch key {
		case "r":
			ap.start(a)
		default:
			ap.stage = assistMenu
		}
	case assistResult:
		if ap.task.List && moveKey(key, &ap.list, len(ap.reply.Items)) {
			return
		}
		switch key {
		case "esc":
			ap.stage = assistMenu
		case "pgup", "up", "k":
			ap.scroll -= 3
		case "pgdown", "down", "j":
			ap.scroll += 3
		case "r":
			ap.start(a)
		case "enter":
			ap.take(a)
		}
	}
}

var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func (ap *assistPanel) draw(a *App, p *painter, b uv.Rectangle) {
	e := &a.plot.Entries[ap.beat]
	inner := a.modal(p, b, 104, b.Dy()-4, "Claude", fmt.Sprintf("beat %d · %s", ap.beat+1, e.Label()))
	w := inner.Dx()
	switch ap.stage {
	case assistMenu:
		n := p.lines(inner, wrap([]span{{"Claude reads the Masterplot, the setting, the cast and each beat with your notes, and gives ideas for the selected beat. A request sends that text to the Claude API. Nothing goes there until you choose a line below.", stFaint}}, w))
		area := body(inner, n+1)
		rows := make([]row, len(llm.Tasks))
		for i, t := range llm.Tasks {
			ls := []line{{{t.Name, stBold}}}
			ls = append(ls, wrap([]span{{t.Desc, stFaint}}, listWidth(area))...)
			rows[i] = row{lines: ls, gap: true}
		}
		p.list(area, rows, &ap.menu, true)
		a.panelFooter(p, inner, "↑↓", "select", "enter", "ask", "esc", "close")
	case assistWorking:
		p.line(inner.Min.X, inner.Min.Y+1, w, line{{spinner[a.spin%len(spinner)] + " ", stAccent}, {ap.task.Name + ": Claude is at work.", stText}})
		a.panelFooter(p, inner, "esc", "stop")
	case assistFailed:
		ls := []line{{{ap.task.Name + " did not work.", stError}}, {}}
		ls = append(ls, wrap([]span{{ap.err.Error(), stText}}, w)...)
		p.lines(body(inner, 0), ls)
		a.panelFooter(p, inner, "r", "try again", "esc", "back")
	case assistResult:
		head := line{{ap.task.Name, stAccent}}
		if ap.reply.Model != "" {
			head = append(head, span{"  " + ap.reply.Model, stFaint})
		}
		p.line(inner.Min.X, inner.Min.Y, w, head)
		area := body(inner, 2)
		use := "add to your note"
		switch ap.task.Task {
		case llm.Questions:
			use = "answer in your note"
		case llm.Synopsis:
			use = "keep as the synopsis"
		}
		if !ap.task.List {
			p.scrolled(area, wrapText(ap.reply.Text, stText, w), &ap.scroll)
			a.panelFooter(p, inner, "enter", use, "r", "ask again", "↑↓", "scroll", "esc", "back")
			return
		}
		rows := make([]row, len(ap.reply.Items))
		for i, it := range ap.reply.Items {
			rows[i] = numbered(fmt.Sprintf("%d.", i+1), stID, []span{{strings.ReplaceAll(it, "\n", " "), stText}}, listWidth(area), 0)
			rows[i].gap = true
		}
		p.list(area, rows, &ap.list, true)
		a.panelFooter(p, inner, "↑↓", "select", "enter", use, "r", "ask again", "esc", "back")
	}
}
