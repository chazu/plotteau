package plotto

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Project is the work of a writer on one story: the branches of the plot,
// the cast, the setting and the notes.
type Project struct {
	Title    string
	Synopsis string
	Cast     map[string]Member
	Setting  Setting
	// Plots are the branches. A branch is a full plot, so that the writer
	// can keep two or three alternatives side by side.
	Plots  []*Plot
	Active int
}

// NewProject makes a project with one empty branch.
func NewProject() *Project {
	return &Project{Plots: []*Plot{{Name: "main"}}}
}

// Plot returns the active branch.
func (p *Project) Plot() *Plot {
	if p.Active < 0 || p.Active >= len(p.Plots) {
		p.Active = 0
	}
	return p.Plots[p.Active]
}

// Clone returns a deep copy of the project.
func (p *Project) Clone() *Project {
	out := *p
	out.Cast = make(map[string]Member, len(p.Cast))
	for k, v := range p.Cast {
		out.Cast[k] = v
	}
	out.Plots = make([]*Plot, len(p.Plots))
	for i, pl := range p.Plots {
		out.Plots[i] = pl.Clone()
	}
	return &out
}

// Fork copies the active branch to a new branch and makes the copy active.
func (p *Project) Fork() *Plot {
	c := p.Plot().Clone()
	used := map[string]bool{}
	for _, pl := range p.Plots {
		used[pl.Name] = true
	}
	for n := len(p.Plots) + 1; ; n++ {
		c.Name = fmt.Sprintf("branch %d", n)
		if !used[c.Name] {
			break
		}
	}
	p.Plots = append(p.Plots, c)
	p.Active = len(p.Plots) - 1
	return c
}

// DropBranch removes branch i. A project keeps one branch.
func (p *Project) DropBranch(i int) bool {
	if len(p.Plots) < 2 || i < 0 || i >= len(p.Plots) {
		return false
	}
	p.Plots = append(p.Plots[:i:i], p.Plots[i+1:]...)
	if p.Active > i || p.Active >= len(p.Plots) {
		p.Active--
	}
	return true
}

// Shared returns the number of entries at the start of branch i that
// are the same as in the active branch.
func (p *Project) Shared(i int) int {
	a, b := p.Plot().Entries, p.Plots[i].Entries
	n := 0
	for n < len(a) && n < len(b) && a[n].Conflict == b[n].Conflict && a[n].Label() == b[n].Label() {
		n++
	}
	return n
}

// Member returns the cast member for a symbol.
func (p *Project) Member(sym string) Member { return p.Cast[sym] }

// SetMember stores a cast member. An empty member leaves the cast.
func (p *Project) SetMember(sym string, m Member) {
	if m.Empty() {
		delete(p.Cast, sym)
		return
	}
	if p.Cast == nil {
		p.Cast = map[string]Member{}
	}
	p.Cast[sym] = m
}

// The form of a project file.
type projectFile struct {
	Format   string            `json:"format"`
	Version  int               `json:"version"`
	Title    string            `json:"title,omitempty"`
	Synopsis string            `json:"synopsis,omitempty"`
	Setting  *Setting          `json:"setting,omitempty"`
	Cast     map[string]Member `json:"cast,omitempty"`
	Active   int               `json:"active"`
	Branches []branchFile      `json:"branches"`
}

type branchFile struct {
	Name       string     `json:"name"`
	Masterplot [3]int     `json:"masterplot"`
	Beats      []beatFile `json:"beats"`
}

type beatFile struct {
	Conflict string   `json:"conflict"`
	Parts    []int    `json:"parts,omitempty"`
	Option   int      `json:"option,omitempty"`
	Changes  []Change `json:"changes,omitempty"`
	Add      []string `json:"add,omitempty"`
	Remove   []string `json:"remove,omitempty"`
	Origin   string   `json:"origin,omitempty"`
	Note     string   `json:"note,omitempty"`
}

const projectFormat = "plotteau-project"

// Save writes the project as JSON. A Conflict is in the file by its id, so
// the file stays small and a reader can edit it.
func (p *Project) Save(w io.Writer) error {
	f := projectFile{
		Format: projectFormat, Version: 1,
		Title: p.Title, Synopsis: p.Synopsis, Cast: p.Cast, Active: p.Active,
	}
	if !p.Setting.Empty() {
		s := p.Setting
		f.Setting = &s
	}
	for _, pl := range p.Plots {
		b := branchFile{Name: pl.Name, Masterplot: [3]int{pl.Masterplot.A, pl.Masterplot.B, pl.Masterplot.C}, Beats: []beatFile{}}
		for i := range pl.Entries {
			e := &pl.Entries[i]
			b.Beats = append(b.Beats, beatFile{
				Conflict: e.Conflict.ID, Parts: e.Parts, Option: e.Option, Changes: e.Subst.Changes(),
				Add: e.Add, Remove: e.Remove, Origin: e.Origin, Note: e.Note,
			})
		}
		f.Branches = append(f.Branches, b)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(f)
}

// LoadProject reads a project file. Each Conflict must be in the dataset.
func LoadProject(r io.Reader, d *Dataset) (*Project, error) {
	var f projectFile
	if err := json.NewDecoder(r).Decode(&f); err != nil {
		return nil, fmt.Errorf("decode project: %w", err)
	}
	if f.Format != projectFormat {
		return nil, fmt.Errorf("not a plotteau project file")
	}
	p := &Project{Title: f.Title, Synopsis: f.Synopsis, Cast: f.Cast, Active: f.Active}
	if f.Setting != nil {
		p.Setting = *f.Setting
	}
	for _, b := range f.Branches {
		pl := &Plot{Name: b.Name, Masterplot: Masterplot{A: b.Masterplot[0], B: b.Masterplot[1], C: b.Masterplot[2]}}
		if d.AClause(pl.Masterplot.A) == nil || d.BClause(pl.Masterplot.B) == nil || d.CClause(pl.Masterplot.C) == nil {
			return nil, fmt.Errorf("branch %q: unknown Masterplot %v", b.Name, b.Masterplot)
		}
		for _, bt := range b.Beats {
			c := d.Conflict(bt.Conflict)
			if c == nil {
				return nil, fmt.Errorf("branch %q: unknown Conflict %q", b.Name, bt.Conflict)
			}
			pl.Entries = append(pl.Entries, Entry{
				Conflict: c, Parts: bt.Parts, Option: bt.Option, Subst: NewSubst(bt.Changes),
				Add: bt.Add, Remove: bt.Remove, Origin: bt.Origin, Note: bt.Note,
			})
		}
		p.Plots = append(p.Plots, pl)
	}
	if len(p.Plots) == 0 {
		return nil, fmt.Errorf("the project has no branch")
	}
	if p.Active < 0 || p.Active >= len(p.Plots) {
		p.Active = 0
	}
	return p, nil
}

// View returns the view of the project: the cast with names and pronouns.
func (p *Project) View(d *Dataset) View {
	return View{D: d, Cast: p.Cast, Names: true, Pronouns: true}
}

// castLines describes the characters of the active branch, one per line.
func (p *Project) castLines(v View) []string {
	var out []string
	for _, sym := range p.Plot().Cast() {
		m := p.Cast[sym]
		line := v.Describe(sym)
		if m.Pronouns != "" {
			line += ", " + m.Pronouns
		}
		if m.Note != "" {
			line += ": " + m.Note
		}
		if m.Secret != "" {
			line += " [secretly " + v.Describe(m.Secret) + "]"
		}
		out = append(out, line)
	}
	return out
}

// Markdown writes the active branch as a Markdown outline. The note of the
// writer leads each beat. The text of the book follows as a quotation.
func (p *Project) Markdown(d *Dataset, v View) string {
	var b strings.Builder
	title := p.Title
	if title == "" {
		title = "Plotto plot"
	}
	fmt.Fprintf(&b, "# %s\n\n", title)
	pl := p.Plot()
	m := pl.Masterplot
	if a, bc, c := d.AClause(m.A), d.BClause(m.B), d.CClause(m.C); a != nil && bc != nil && c != nil {
		b.WriteString("## Masterplot\n\n")
		fmt.Fprintf(&b, "- A %d: %s,\n", a.Number, clauseText(a.Text))
		fmt.Fprintf(&b, "- B %d: %s,\n", bc.Number, clauseText(bc.Text))
		fmt.Fprintf(&b, "- C %d: %s.\n\n", c.Number, clauseText(c.Text))
	}
	if p.Synopsis != "" {
		fmt.Fprintf(&b, "## Synopsis\n\n%s\n\n", p.Synopsis)
	}
	if !p.Setting.Empty() {
		b.WriteString("## Setting\n\n")
		for _, l := range p.Setting.Lines() {
			fmt.Fprintf(&b, "- %s: %s\n", l[0], l[1])
		}
		b.WriteString("\n")
	}
	heading := "## Plot"
	if len(p.Plots) > 1 {
		heading += " (branch “" + pl.Name + "”)"
	}
	b.WriteString(heading + "\n\n")
	for i := range pl.Entries {
		e := &pl.Entries[i]
		if e.Note == "" {
			fmt.Fprintf(&b, "%d. **%s.** %s\n", i+1, e.Label(), v.Text(e))
			continue
		}
		fmt.Fprintf(&b, "%d. %s\n\n", i+1, strings.ReplaceAll(strings.TrimSpace(e.Note), "\n", "\n\n   "))
		fmt.Fprintf(&b, "   > **%s.** %s\n\n", e.Label(), v.Text(e))
	}
	if cast := p.castLines(v); len(cast) > 0 {
		b.WriteString("\n## Characters\n\n")
		for _, l := range cast {
			fmt.Fprintf(&b, "- %s\n", l)
		}
	}
	if len(p.Plots) > 1 {
		b.WriteString("\n## Other branches\n\n")
		for i, o := range p.Plots {
			if i != p.Active {
				fmt.Fprintf(&b, "- %s: %d Conflicts, the same as this branch up to beat %d\n", o.Name, len(o.Entries), p.Shared(i))
			}
		}
	}
	return b.String()
}

// Outline writes the active branch as plain text for a terminal.
func (p *Project) Outline(d *Dataset, v View) string {
	var b strings.Builder
	pl := p.Plot()
	if p.Title != "" {
		b.WriteString(p.Title + "\n\n")
	}
	if s := pl.Masterplot.Sentence(d); s != "" {
		b.WriteString(s + "\n\n")
	}
	for i := range pl.Entries {
		e := &pl.Entries[i]
		fmt.Fprintf(&b, "%s. %s\n", e.Label(), v.Text(e))
		if e.Note != "" {
			fmt.Fprintf(&b, "    ✎ %s\n", strings.ReplaceAll(strings.TrimSpace(e.Note), "\n", "\n      "))
		}
	}
	return b.String()
}

// Brief describes the project in plain text: the Masterplot, the setting,
// the cast and each beat with its note. It is the context for an assistant.
func (p *Project) Brief(d *Dataset, v View) string {
	var b strings.Builder
	pl := p.Plot()
	if p.Title != "" {
		fmt.Fprintf(&b, "Title: %s\n", p.Title)
	}
	if s := pl.Masterplot.Sentence(d); s != "" {
		fmt.Fprintf(&b, "Masterplot: %s\n", s)
	}
	for _, l := range p.Setting.Lines() {
		fmt.Fprintf(&b, "%s: %s\n", l[0], l[1])
	}
	if cast := p.castLines(v); len(cast) > 0 {
		b.WriteString("\nCast:\n")
		for _, l := range cast {
			fmt.Fprintf(&b, "- %s\n", l)
		}
	}
	b.WriteString("\nBeats:\n")
	for i := range pl.Entries {
		e := &pl.Entries[i]
		fmt.Fprintf(&b, "%d. [%s] %s\n", i+1, e.Conflict.Subgroup, v.Text(e))
		if e.Note != "" {
			fmt.Fprintf(&b, "   Writer's version: %s\n", strings.ReplaceAll(strings.TrimSpace(e.Note), "\n", " "))
		}
	}
	return b.String()
}

// Beats returns the beats of the active branch where a character appears.
// The first beat is 1.
func (pl *Plot) Beats(sym string) []int {
	var out []int
	for i := range pl.Entries {
		for _, s := range pl.Entries[i].Cast() {
			if s == sym {
				out = append(out, i+1)
				break
			}
		}
	}
	return out
}
