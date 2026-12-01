// Command plotteau explores plots with the method of Plotto, the 1928 book
// by William Wallace Cook.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/chazu/plotteau/data"
	"github.com/chazu/plotteau/internal/llm"
	"github.com/chazu/plotteau/internal/plotto"
	"github.com/chazu/plotteau/internal/tui"
)

type config struct {
	dataPath string
	seed     uint64
	gen      int
	plain    bool
	model    string
	project  string
}

func main() {
	var c config
	flag.StringVar(&c.dataPath, "data", "", "path of a dataset in JSON to use instead of the embedded Plotto data")
	flag.Uint64Var(&c.seed, "seed", 0, "seed for random choices (0 uses the clock)")
	flag.IntVar(&c.gen, "gen", 0, "do not start the interface: print a random plot of this number of Conflicts")
	flag.BoolVar(&c.plain, "plain", false, "show only what the book gives: turn off names, questions, reverse links, marks and the assistant")
	flag.StringVar(&c.model, "model", os.Getenv("PLOTTEAU_MODEL"), "Claude model for the assistant (default "+llm.DefaultModel+", or $PLOTTEAU_MODEL)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "plotteau explores plots with the method of Plotto.")
		fmt.Fprintln(os.Stderr, "\nUsage: plotteau [flags] [project.json]")
		fmt.Fprintln(os.Stderr, "\nA project file holds a plot with its branches, notes, cast and setting.")
		fmt.Fprintln(os.Stderr, "plotteau opens the file, or makes it on the first save.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	c.project = flag.Arg(0)

	if err := run(c); err != nil {
		fmt.Fprintln(os.Stderr, "plotteau:", err)
		os.Exit(1)
	}
}

func run(c config) error {
	d, err := load(c.dataPath)
	if err != nil {
		return err
	}
	seed := c.seed
	if seed == 0 {
		seed = uint64(time.Now().UnixNano())
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))

	if c.gen > 0 {
		p := plotto.Generate(d, plotto.RandomMasterplot(d, rng), c.gen, rng)
		fmt.Print(p.Outline(d))
		return nil
	}

	app := tui.New(d, rng)
	if c.plain {
		app.SetOptions(tui.PlainOptions())
	} else {
		if dir, err := os.UserConfigDir(); err == nil {
			app.OptionsPath = filepath.Join(dir, "plotteau", "options.json")
		}
		app.SetOptions(tui.LoadOptions(app.OptionsPath))
		app.Assistant = llm.NewClaude(c.model)
	}
	if c.project != "" {
		proj, err := openProject(c.project, d)
		if err != nil {
			return err
		}
		app.Open(proj, c.project)
	}
	if err := tui.Run(app); err != nil {
		return err
	}
	// The plot goes to the terminal after the interface closes, so that it
	// stays in the scrollback.
	if len(app.Plot().Entries) > 0 {
		fmt.Print(app.Project().Outline(d, app.View()))
	}
	return nil
}

func load(path string) (*plotto.Dataset, error) {
	if path == "" {
		return data.Load()
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return plotto.Load(f)
}

// openProject reads a project file. A file that does not exist gives a new
// project, which the first save writes to that path.
func openProject(path string, d *plotto.Dataset) (*plotto.Project, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return plotto.NewProject(), nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p, err := plotto.LoadProject(f, d)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}
