package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chazu/plotteau/internal/llm"
	"github.com/chazu/plotteau/internal/plotto"
)

// newPlotApp makes an app with the default options and a plot of one
// Conflict, 1173.
func newPlotApp(t *testing.T) *App {
	t.Helper()
	a := newFullApp(t)
	keys(a, "enter", "enter")
	if plotIDs(a) != "1173" {
		t.Fatalf("plot: %q", plotIDs(a))
	}
	return a
}

func TestNotebook(t *testing.T) {
	a := newPlotApp(t)
	keys(a, "i")
	mustContain(t, render(a, 110, 34), "Your version of beat 1", "The book: A, a pretender, encounters B")
	keys(a, "Mara meets a forger.", "ctrl+j", "He knows her.", "enter")
	if got := a.plot.Entries[0].Note; got != "Mara meets a forger.\nHe knows her." {
		t.Fatalf("note: %q", got)
	}
	// The cast: a name and pronouns for A.
	keys(a, "C")
	mustContain(t, render(a, 110, 34), "Cast", "no name", "male protagonist", "beat 1")
	keys(a, "enter", "Mara, she, a customs clerk", "enter")
	if m := a.proj.Member("A"); m != (plotto.Member{Name: "Mara", Pronouns: "she", Note: "a customs clerk"}) {
		t.Fatalf("member: %+v", m)
	}
	mustContain(t, render(a, 110, 34), "Mara (she)", "a customs clerk")
	keys(a, "esc", "T", "The Ferry", "enter")
	s := render(a, 110, 34)
	mustContain(t, s, "✎ Mara meets a forger.", "He knows her.", "Mara, a pretender, encounters B", "The Ferry ●",
		"is not what he or she seems to be")

	// Names off shows the symbols again.
	keys(a, "C", "N", "esc")
	mustContain(t, render(a, 110, 34), "A, a pretender, encounters B")
	keys(a, "C", "N", "esc")

	// Save, and read the file back.
	keys(a, "s")
	path := filepath.Join(a.SaveDir, "plot-20261128-210000.json")
	if a.dirty || a.path != path {
		t.Fatalf("after save: dirty %v, path %q, status %q", a.dirty, a.path, a.status)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	proj, err := plotto.LoadProject(f, a.d)
	if err != nil {
		t.Fatal(err)
	}
	if proj.Title != "The Ferry" || proj.Member("A").Name != "Mara" || proj.Plot().Entries[0].Note != a.plot.Entries[0].Note {
		t.Errorf("the file: %+v", proj)
	}
	keys(a, "w")
	md, err := os.ReadFile(filepath.Join(a.SaveDir, "plot-20261128-210000.md"))
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, string(md), "# The Ferry", "1. Mara meets a forger.", "> **1173.** Mara, a pretender", "- Mara (A, male protagonist), she: a customs clerk")

	// A second app opens the project on the plot screen.
	b := newFullApp(t)
	b.Open(proj, path)
	if b.screen != screenExplore || plotIDs(b) != "1173" || b.plot.Masterplot != a.plot.Masterplot {
		t.Fatalf("open: screen %d, plot %q, %+v", b.screen, plotIDs(b), b.plot.Masterplot)
	}
	mustContain(t, render(b, 110, 34), "The Ferry", "✎ Mara meets a forger.")
	keys(b, "q")
	if !b.Done() {
		t.Error("a project with no changes quits at once")
	}

	// Changes that are not in the file: q asks first.
	keys(a, "i", "!", "enter", "q")
	if a.Done() || a.overlay != overlayPanel {
		t.Fatal("q should ask about the changes")
	}
	mustContain(t, render(a, 110, 34), "changes that are not in a file", "save and quit")
	keys(a, "esc")
	if a.overlay != overlayNone || a.Done() {
		t.Fatal("esc should go back")
	}
	keys(a, "q", "s")
	if !a.Done() || a.dirty {
		t.Error("s should save and quit")
	}
}

func TestBranches(t *testing.T) {
	a := newPlotApp(t)
	keys(a, "[")
	if !a.statusErr {
		t.Error("one branch: [ should fail")
	}
	keys(a, "f")
	if len(a.proj.Plots) != 2 || a.proj.Active != 1 || a.plot != a.proj.Plots[1] {
		t.Fatalf("fork: %d plots, active %d", len(a.proj.Plots), a.proj.Active)
	}
	keys(a, "left", "enter") // a lead-up, in the new branch only
	if len(a.plot.Entries) != 2 || len(a.proj.Plots[0].Entries) != 1 {
		t.Fatalf("the branches: %d and %d Conflicts", len(a.proj.Plots[0].Entries), len(a.plot.Entries))
	}
	mustContain(t, render(a, 120, 34), "branch 2/2 “branch 2”")
	keys(a, "]")
	if a.proj.Active != 0 || plotIDs(a) != "1173" {
		t.Fatalf("after ]: active %d, %q", a.proj.Active, plotIDs(a))
	}
	keys(a, "B")
	mustContain(t, render(a, 120, 34), "Branches", "● main", "branch 2", "the same up to beat 0")
	keys(a, "down", "n", "ctrl+u", "with a lead-up", "enter")
	if a.proj.Plots[1].Name != "with a lead-up" {
		t.Errorf("name: %q", a.proj.Plots[1].Name)
	}
	keys(a, "enter")
	if a.proj.Active != 1 || a.overlay != overlayNone || len(a.plot.Entries) != 2 {
		t.Fatalf("enter goes to the branch: active %d", a.proj.Active)
	}
	keys(a, "B", "x")
	if len(a.proj.Plots) != 1 || plotIDs(a) != "1173" {
		t.Fatalf("after remove: %d plots, %q", len(a.proj.Plots), plotIDs(a))
	}
	keys(a, "x")
	if !a.statusErr {
		t.Error("the last branch must stay")
	}
	keys(a, "esc", "u")
	if len(a.proj.Plots) != 2 {
		t.Errorf("undo brings the branch back: %d plots", len(a.proj.Plots))
	}
}

func TestQuestionsPanel(t *testing.T) {
	a := newPlotApp(t)
	mustContain(t, render(a, 120, 40), "Ask", "? What small thing would end the pretence?")
	keys(a, "a")
	q := a.panel.(*questionPanel)
	if len(q.qs) < 3 {
		t.Fatalf("%d questions", len(q.qs))
	}
	mustContain(t, render(a, 120, 34), "Questions about beat 1", "pretence", "answer in your note")
	keys(a, "enter")
	mustContain(t, render(a, 120, 34), "? "+q.qs[0].Text[:30])
	keys(a, "A loose thread.", "enter")
	keys(a, "a", "down", "enter", "Second answer.", "enter")
	if got := a.plot.Entries[0].Note; got != "A loose thread.\nSecond answer." {
		t.Errorf("note: %q", got)
	}
	// The option turns the questions below the plot off.
	a.opts.Questions = false
	if s := render(a, 120, 40); strings.Contains(s, "a to answer") {
		t.Error("the Ask panel should be off")
	}
}

func TestReverseLinksAndMarks(t *testing.T) {
	a := newPlotApp(t)
	steps := a.steps(colCarryOns)
	rev := -1
	for i, s := range steps {
		if s.Reverse {
			rev = i
			break
		}
	}
	plain := newTestApp(t)
	keys(plain, "enter", "enter")
	if rev < 0 || len(plain.steps(colCarryOns)) != rev {
		t.Fatalf("1173 has %d steps, the first reverse one is %d, the book has %d", len(steps), rev, len(plain.steps(colCarryOns)))
	}
	keys(a, "right")
	for i := 0; i < rev; i++ {
		keys(a, "down")
	}
	s := render(a, 120, 40)
	mustContain(t, s, "↩", "Reverse link: the book names 1173 as a lead-up in the list of "+steps[rev].Last(), "⇢", "Shape  Simulation")
	keys(a, "enter")
	last := a.plot.Entries[1]
	if last.Conflict.ID != steps[rev].Last() || last.Origin != "reverse carry-on of 1173" {
		t.Fatalf("after a reverse step: %s, %q", last.Conflict.ID, last.Origin)
	}
	// With the options off, the screen has none of the marks.
	s = render(plain, 120, 40)
	for _, mark := range []string{"↩", "⇢", "↷", "Shape  ", "a to answer"} {
		if strings.Contains(s, mark) {
			t.Errorf("the plain screen has %q", mark)
		}
	}
}

func TestBridge(t *testing.T) {
	a := newPlotApp(t)
	// From the last beat, the bridge goes to an ending of the C Clause.
	keys(a, "b")
	bp := a.panel.(*bridgePanel)
	if bp.mode != bridgeEnding || len(bp.paths) == 0 {
		t.Fatalf("bridge to an ending: mode %d, %d chains", bp.mode, len(bp.paths))
	}
	mustContain(t, render(a, 120, 40), "Bridge", "an ending of C 2", "put it in the plot")
	keys(a, "down")
	want := bp.paths[1].IDs()
	keys(a, "enter")
	if got := plotIDs(a); !strings.HasPrefix(got, "1173 | ") || len(a.plot.Entries) != 1+len(want) {
		t.Fatalf("after the bridge: %q, want 1173 and %v", got, want)
	}
	end := a.plot.Entries[len(a.plot.Entries)-1]
	if !end.Conflict.IsTerminalFor(2) || a.lists[colPlot].sel != len(a.plot.Entries)-1 {
		t.Errorf("the bridge should end at an ending of C 2: %s", end.Conflict.ID)
	}

	// Between two beats, the bridge keeps both and puts Conflicts between.
	keys(a, "u", "/", "1461a", "enter", "home", "b")
	bp = a.panel.(*bridgePanel)
	if bp.mode != bridgeNext || len(bp.paths) == 0 {
		t.Fatalf("bridge to the next beat: mode %d, %d chains", bp.mode, len(bp.paths))
	}
	mustContain(t, render(a, 120, 40), "the next beat: 1461a")
	n := len(bp.paths[0].IDs()) - 1
	keys(a, "enter")
	ids := strings.Split(plotIDs(a), " | ")
	if len(ids) != 2+n || n < 1 || ids[0] != "1173" || !strings.HasPrefix(ids[len(ids)-1], "1461a") {
		t.Fatalf("after the bridge between two beats: %v", ids)
	}

	// A target from the search.
	keys(a, "home", "b", "/", "364d", "enter")
	bp = a.panel.(*bridgePanel)
	if a.overlay != overlayPanel || bp.mode != bridgeChosen || bp.target.ID != "364d" {
		t.Fatalf("a chosen target: overlay %d, mode %d", a.overlay, bp.mode)
	}
	keys(a, "tab")
	if bp.mode != bridgeNext {
		t.Errorf("tab goes to the next target: %d", bp.mode)
	}
	keys(a, "esc")
	if a.overlay != overlayNone {
		t.Error("esc closes the bridge")
	}
}

func TestUnmaskAndPointOfView(t *testing.T) {
	a := newPlotApp(t)
	keys(a, "U")
	mustContain(t, render(a, 120, 34), "No pair fits yet")
	// 1180 has A-4, a stranger.
	keys(a, "esc", "/", "1180", "enter", "U")
	u := a.panel.(*unmaskPanel)
	if len(u.items) == 0 || u.items[0].Mask != "A-4" {
		t.Fatalf("unmask: %+v", u.items)
	}
	mustContain(t, render(a, 120, 34), "What if A-4, the male stranger, is", "not in the plot")
	face := u.items[0].Face
	keys(a, "enter")
	if a.proj.Member("A-4").Secret != face {
		t.Fatalf("the twist: %+v", a.proj.Member("A-4"))
	}
	mustContain(t, render(a, 120, 34), "✓")
	keys(a, "esc", "a")
	mustContain(t, render(a, 120, 40), "A-4 is "+face+" in secret")
	keys(a, "esc", "C")
	mustContain(t, render(a, 120, 34), "in secret:")
	keys(a, "esc", "U", "enter")
	if a.proj.Member("A-4").Secret != "" {
		t.Error("enter drops the twist again")
	}

	// The point of view of B.
	keys(a, "esc", "v", "down")
	mustContain(t, render(a, 120, 34), "The plot as B (female protagonist) lives it", "Beat 2 happens after the last beat of B")
	keys(a, "tab")
	mustContain(t, render(a, 120, 34), "The whole plot with B as A, and A as B", "B, a pretender, encounters A")
	keys(a, "enter")
	if a.overlay != overlaySearch || len(a.search.subst) != 2 {
		t.Fatalf("enter opens the search for a subplot: overlay %d, %v", a.overlay, a.search.subst)
	}
	mustContain(t, render(a, 120, 34), "A Conflict with B as the protagonist", "Each Conflict is shown with tr A & B")
	keys(a, "958", "enter")
	e := a.current()
	if e.Conflict.ID != "958" || e.Origin != "subplot of B" || !strings.HasPrefix(e.Text(), "B takes issue") {
		t.Fatalf("the subplot: %s %q %q", e.Label(), e.Origin, e.Text())
	}
}

func TestSettingAndAlike(t *testing.T) {
	a := newPlotApp(t)
	keys(a, "t")
	mustContain(t, render(a, 120, 34), "Setting card", "The time of the story")
	keys(a, "r")
	card := a.proj.Setting
	if len(card.Lines()) != 4 {
		t.Fatalf("card: %+v", card)
	}
	keys(a, "down", "enter")
	if a.proj.Setting.Place == card.Place || a.proj.Setting.Era != card.Era {
		t.Errorf("enter deals one line again: %+v", a.proj.Setting)
	}
	keys(a, "e", "ctrl+u", "a ferry office", "enter", "esc")
	if a.proj.Setting.Place != "a ferry office" {
		t.Errorf("place: %q", a.proj.Setting.Place)
	}
	mustContain(t, render(a, 120, 34), "Setting  "+card.Era, "a ferry office")
	keys(a, "t", "x", "esc")
	if !a.proj.Setting.Empty() {
		t.Error("x clears the card")
	}

	keys(a, "L")
	if a.search.similar == nil || len(a.search.results) == 0 {
		t.Fatal("L finds Conflicts like the selected one")
	}
	mustContain(t, render(a, 120, 34), "Conflicts like 1173", "words most like those of 1173")
	first := a.search.results[0].Conflict.ID
	keys(a, "enter")
	if e := a.current(); e.Conflict.ID != first || e.Origin != "like 1173" {
		t.Errorf("the Conflict: %s %q", e.Conflict.ID, e.Origin)
	}
}

// fakeAssistant answers with a fixed reply. With a block channel, it waits
// until the channel closes or the request stops.
type fakeAssistant struct {
	reply llm.Reply
	err   error
	reqs  []llm.Request
	block chan struct{}
}

func (f *fakeAssistant) Complete(ctx context.Context, req llm.Request) (llm.Reply, error) {
	f.reqs = append(f.reqs, req)
	if f.block != nil {
		select {
		case <-f.block:
		case <-ctx.Done():
			return llm.Reply{}, ctx.Err()
		}
	}
	return f.reply, f.err
}

func TestAssistant(t *testing.T) {
	a := newPlotApp(t)
	keys(a, "p")
	if !a.statusErr {
		t.Error("with no assistant, p should fail")
	}
	fake := &fakeAssistant{reply: llm.Reply{Items: []string{"Version one.", "Version two.", "Version three."}, Model: "test-model"}}
	a.Assistant = fake
	keys(a, "i", "My note.", "enter", "p")
	mustContain(t, render(a, 120, 34), "Claude", "Three concrete versions", "A request sends that text to the Claude API")
	if len(fake.reqs) != 0 {
		t.Fatal("no request goes out before the user asks")
	}
	keys(a, "enter")
	mustContain(t, render(a, 120, 34), "Version two.", "test-model", "add to your note")
	req := fake.reqs[0]
	if !req.List || !strings.Contains(req.Prompt, "A, a pretender, encounters B") || !strings.Contains(req.Prompt, "Writer's version: My note.") || !strings.Contains(req.Prompt, "three versions of beat 1") {
		t.Errorf("the request: %+v", req)
	}
	keys(a, "down", "enter")
	if got := a.plot.Entries[0].Note; got != "My note.\nVersion two." || a.overlay != overlayNone {
		t.Fatalf("note: %q", got)
	}

	// A question from Claude opens the note with the question above it.
	keys(a, "p", "down", "down", "enter", "enter")
	if n, ok := a.panel.(*notePanel); !ok || n.ask != "Version one." {
		t.Fatalf("a question should open the note: %T", a.panel)
	}
	keys(a, "esc")

	// The synopsis goes into the project.
	fake.reply = llm.Reply{Text: "The whole story."}
	keys(a, "p", "end", "enter")
	mustContain(t, render(a, 120, 34), "The whole story.", "keep as the synopsis")
	keys(a, "enter")
	if a.proj.Synopsis != "The whole story." {
		t.Errorf("synopsis: %q", a.proj.Synopsis)
	}

	// An error shows, and esc goes back to the menu.
	fake.err = errors.New("the Claude API did not accept the credentials")
	keys(a, "p", "enter")
	mustContain(t, render(a, 120, 34), "did not work", "did not accept the credentials", "try again")
	keys(a, "esc")
	if ap := a.panel.(*assistPanel); ap.stage != assistMenu {
		t.Errorf("stage %d", ap.stage)
	}
	keys(a, "esc")

	// The option turns the assistant off.
	a.opts.Assistant = false
	keys(a, "p")
	if a.overlay != overlayNone || !a.statusErr {
		t.Error("with the option off, p should fail")
	}
}

// TestAssistantInBackground uses the background path, as the terminal does.
func TestAssistantInBackground(t *testing.T) {
	a := newPlotApp(t)
	a.Inline = false
	fake := &fakeAssistant{reply: llm.Reply{Text: "Plain words."}, block: make(chan struct{})}
	a.Assistant = fake
	wait := func() {
		t.Helper()
		select {
		case done := <-a.Async():
			done()
		case <-time.After(5 * time.Second):
			t.Fatal("no result from the background work")
		}
	}

	keys(a, "p", "down", "enter")
	ap := a.panel.(*assistPanel)
	if !a.Busy() || ap.stage != assistWorking {
		t.Fatalf("busy %v, stage %d", a.Busy(), ap.stage)
	}
	a.Tick()
	mustContain(t, render(a, 120, 34), "Modernize this beat: Claude is at work.", "stop")
	close(fake.block)
	wait()
	if a.Busy() || ap.stage != assistResult || ap.reply.Text != "Plain words." {
		t.Fatalf("after the answer: busy %v, stage %d", a.Busy(), ap.stage)
	}

	// esc stops a request. Its late answer changes nothing.
	fake.block = make(chan struct{})
	keys(a, "r")
	if ap.stage != assistWorking {
		t.Fatalf("r asks again: stage %d", ap.stage)
	}
	keys(a, "esc")
	if ap.stage != assistMenu {
		t.Fatalf("esc stops: stage %d", ap.stage)
	}
	wait()
	if a.Busy() || ap.stage != assistMenu {
		t.Errorf("after a stopped request: busy %v, stage %d", a.Busy(), ap.stage)
	}
}

func TestOptions(t *testing.T) {
	a := newPlotApp(t)
	a.OptionsPath = filepath.Join(t.TempDir(), "plotteau", "options.json")
	keys(a, "O")
	mustContain(t, render(a, 120, 40), "Options", "[x] Names", "[x] Reverse links")
	keys(a, "space", "down", "down", "down", "enter")
	if a.opts.Names || a.opts.Reverse || !a.opts.Questions {
		t.Fatalf("options: %+v", a.opts)
	}
	mustContain(t, render(a, 120, 40), "[ ] Names", "[ ] Reverse links")
	got := LoadOptions(a.OptionsPath)
	if got != a.opts {
		t.Errorf("the file has %+v, want %+v", got, a.opts)
	}
	if LoadOptions(filepath.Join(t.TempDir(), "none.json")) != DefaultOptions() || LoadOptions("") != DefaultOptions() {
		t.Error("a missing file gives the defaults")
	}
}

// TestDrawPanelsAllSizes draws each panel at many sizes. A wrong rectangle
// makes the draw code panic.
func TestDrawPanelsAllSizes(t *testing.T) {
	a := newPlotApp(t)
	a.Assistant = &fakeAssistant{reply: llm.Reply{Items: []string{strings.Repeat("A long answer. ", 40)}}}
	keys(a, "/", "1180", "enter", "i", strings.Repeat("A long note. ", 60), "enter", "t", "r", "esc", "f")
	steps := [][]string{{"i"}, {"esc", "a"}, {"esc", "C"}, {"enter"}, {"esc", "esc", "U"}, {"esc", "v"}, {"tab"}, {"esc", "t"},
		{"esc", "home", "b"}, {"tab"}, {"esc", "B"}, {"esc", "L"}, {"esc", "O"}, {"esc", "p"}, {"enter"}, {"esc", "esc", "T"}, {"esc", "q"}}
	for _, step := range steps {
		keys(a, step...)
		for _, size := range [][2]int{{60, 16}, {61, 17}, {80, 24}, {100, 30}, {132, 43}, {200, 60}} {
			render(a, size[0], size[1])
		}
	}
	if a.Done() {
		t.Error("the last step should ask about the changes")
	}
}
