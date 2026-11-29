// Command plotto-import converts the upstream Plotto sources to the JSON
// dataset that plotteau embeds.
//
//	plotto-import -xml plotto-original-corrected.xml -txt plotto.txt -out data/plotto.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/chazu/plotteau/internal/importer"
	"github.com/chazu/plotteau/internal/plotto"
)

func main() {
	xmlPath := flag.String("xml", "", "path of plotto-original-corrected.xml from eykd/plottoxml")
	txtPath := flag.String("txt", "", "path of plotto.txt from garykac/plotto (optional)")
	outPath := flag.String("out", "data/plotto.json", "path of the JSON file to write")
	xmlCommit := flag.String("xml-commit", "", "git commit of the plottoxml source")
	txtCommit := flag.String("txt-commit", "", "git commit of the garykac/plotto source")
	flag.Parse()

	if err := run(*xmlPath, *txtPath, *outPath, *xmlCommit, *txtCommit); err != nil {
		fmt.Fprintln(os.Stderr, "plotto-import:", err)
		os.Exit(1)
	}
}

func run(xmlPath, txtPath, outPath, xmlCommit, txtCommit string) error {
	if xmlPath == "" {
		return fmt.Errorf("the -xml flag is necessary")
	}
	xf, err := os.Open(xmlPath)
	if err != nil {
		return err
	}
	defer xf.Close()

	var txt *os.File
	if txtPath != "" {
		if txt, err = os.Open(txtPath); err != nil {
			return err
		}
		defer txt.Close()
	}

	var d *plotto.Dataset
	var rep *importer.Report
	if txt != nil {
		d, rep, err = importer.Import(xf, txt)
	} else {
		d, rep, err = importer.Import(xf, nil)
	}
	if err != nil {
		return err
	}

	d.Meta.Sources = []plotto.Source{{
		Name:    "plottoxml",
		URL:     "https://github.com/eykd/plottoxml",
		Commit:  xmlCommit,
		License: "CC0 1.0",
	}}
	if txt != nil {
		d.Meta.Sources = append(d.Meta.Sources, plotto.Source{
			Name:    "garykac/plotto",
			URL:     "https://github.com/garykac/plotto",
			Commit:  txtCommit,
			License: "public domain text (1928)",
		})
	}

	out, err := json.MarshalIndent(d, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(outPath, append(out, '\n'), 0o644); err != nil {
		return err
	}

	fmt.Printf("conflicts:            %d\n", rep.Conflicts)
	fmt.Printf("links:                %d\n", rep.Links)
	fmt.Printf("B clause assigned:    %d\n", rep.BClauseAssigned)
	fmt.Printf("terminal entries:     %d\n", rep.TerminalLines)
	fmt.Printf("terminal assigned:    %d\n", rep.TerminalAssigned)
	fmt.Printf("terminal not matched: %d\n", len(rep.TerminalUnmatched))
	for _, u := range rep.TerminalUnmatched {
		fmt.Printf("  %s\n", u)
	}
	fmt.Printf("wrote %s (%d bytes)\n", outPath, len(out)+1)
	return nil
}
