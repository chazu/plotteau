// Command plotteau explores plots with the method of Plotto, the 1928 book
// by William Wallace Cook.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/chazu/plotteau/data"
	"github.com/chazu/plotteau/internal/plotto"
	"github.com/chazu/plotteau/internal/tui"
)

func main() {
	dataPath := flag.String("data", "", "path of a dataset in JSON to use instead of the embedded Plotto data")
	seed := flag.Uint64("seed", 0, "seed for random choices (0 uses the clock)")
	gen := flag.Int("gen", 0, "do not start the interface: print a random plot of this number of Conflicts")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "plotteau explores plots with the method of Plotto.")
		fmt.Fprintln(os.Stderr, "\nUsage: plotteau [flags]")
		flag.PrintDefaults()
	}
	flag.Parse()

	if err := run(*dataPath, *seed, *gen); err != nil {
		fmt.Fprintln(os.Stderr, "plotteau:", err)
		os.Exit(1)
	}
}

func run(dataPath string, seed uint64, gen int) error {
	d, err := load(dataPath)
	if err != nil {
		return err
	}
	if seed == 0 {
		seed = uint64(time.Now().UnixNano())
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))

	if gen > 0 {
		p := plotto.Generate(d, plotto.RandomMasterplot(d, rng), gen, rng)
		fmt.Print(p.Outline(d))
		return nil
	}

	app := tui.New(d, rng)
	if err := tui.Run(app); err != nil {
		return err
	}
	// The plot goes to the terminal after the interface closes, so that it
	// stays in the scrollback.
	if p := app.Plot(); len(p.Entries) > 0 {
		fmt.Print(p.Outline(d))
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
