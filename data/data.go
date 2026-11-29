// Package data embeds the Plotto dataset.
//
// The file plotto.json is generated. Run "make data" to build it again from
// the upstream sources.
package data

import (
	"bytes"
	_ "embed"

	"github.com/chazu/plotteau/internal/plotto"
)

//go:embed plotto.json
var plottoJSON []byte

// Load returns the embedded dataset.
func Load() (*plotto.Dataset, error) {
	return plotto.Load(bytes.NewReader(plottoJSON))
}
