package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Options turn the additions of plotteau on and off. With all options off,
// plotteau shows only what the book gives.
type Options struct {
	// Names shows the names of the cast in the place of the symbols.
	Names bool `json:"names"`
	// Pronouns corrects "he" and "she" for a changed or named character.
	Pronouns bool `json:"pronouns"`
	// Questions shows questions about the selected beat.
	Questions bool `json:"questions"`
	// Reverse adds the references that the book prints only at the other
	// Conflict to the lead-ups and carry-ons.
	Reverse bool `json:"reverse"`
	// Distance shows the number of steps from a Conflict to an ending.
	Distance bool `json:"distance"`
	// Shape shows the themes of the plot in a row, and marks a suggestion
	// that goes to a different theme.
	Shape bool `json:"shape"`
	// Assistant lets the "p" key send the plot to a language model.
	Assistant bool `json:"assistant"`
}

// DefaultOptions has all additions on.
func DefaultOptions() Options {
	return Options{Names: true, Pronouns: true, Questions: true, Reverse: true, Distance: true, Shape: true, Assistant: true}
}

// PlainOptions has all additions off.
func PlainOptions() Options { return Options{} }

// SetOptions gives the app its options.
func (a *App) SetOptions(o Options) { a.opts = o }

// Options returns the options of the app.
func (a *App) Options() Options { return a.opts }

// LoadOptions reads the options file. A missing file gives the defaults.
func LoadOptions(path string) Options {
	o := DefaultOptions()
	if path == "" {
		return o
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return o
	}
	if err := json.Unmarshal(data, &o); err != nil {
		return DefaultOptions()
	}
	return o
}

// saveOptions writes the options file, when the app has one.
func (a *App) saveOptions() {
	if a.OptionsPath == "" {
		return
	}
	data, err := json.MarshalIndent(a.opts, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(a.OptionsPath), 0o755); err != nil {
		a.fail("options not saved: %v", err)
		return
	}
	if err := os.WriteFile(a.OptionsPath, append(data, '\n'), 0o644); err != nil {
		a.fail("options not saved: %v", err)
	}
}

// optionList describes the options for the options panel.
var optionList = []struct {
	name, desc string
	get        func(o *Options) *bool
}{
	{"Names", "Show the names of the cast in the place of the symbols A, B, A-3.", func(o *Options) *bool { return &o.Names }},
	{"Pronouns", "Correct “he” and “she” for a character that a change or the cast gives a different pronoun. This is a rule of thumb.", func(o *Options) *bool { return &o.Pronouns }},
	{"Questions", "Show questions about the selected beat below the plot.", func(o *Options) *bool { return &o.Questions }},
	{"Reverse links", "Add the Conflicts that point to this one from their own lists. They have the mark ↩.", func(o *Options) *bool { return &o.Reverse }},
	{"Distance to an ending", "Show the number of steps from a Conflict to an ending of the C Clause, as ⇢2.", func(o *Options) *bool { return &o.Distance }},
	{"Shape", "Show the themes of the plot in a row, and mark a suggestion that turns to a different theme with ↷.", func(o *Options) *bool { return &o.Shape }},
	{"Assistant", "Let the p key send the plot and your notes to Claude for ideas. It needs credentials for the Claude API.", func(o *Options) *bool { return &o.Assistant }},
}
