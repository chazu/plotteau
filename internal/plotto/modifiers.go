package plotto

import (
	"fmt"
	"regexp"
	"strings"
)

var modifierKeyword = regexp.MustCompile(`(?:^|\s)(ch|tr)\s`)

// ParseModifiers reads symbol changes in the notation of the book. The
// keywords are in lower case, because CH is also a character symbol.
//
//	ch A to B              change A to B
//	tr A & B               transpose A and B
//	ch A to B & A-4 to A   two changes
//	ch A-3 to A & tr B & B-3
func ParseModifiers(input string) ([]Change, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("type a change, for example: ch A to B")
	}
	locs := modifierKeyword.FindAllStringSubmatchIndex(input, -1)
	if len(locs) == 0 || strings.TrimSpace(input[:locs[0][2]]) != "" {
		return nil, fmt.Errorf("start with ch or tr, for example: ch A to B")
	}
	var out []Change
	for i, loc := range locs {
		keyword := input[loc[2]:loc[3]]
		end := len(input)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		body := strings.TrimSpace(input[loc[1]:end])
		body = strings.TrimSpace(strings.TrimSuffix(body, "&"))
		switch keyword {
		case "tr":
			x, y, ok := strings.Cut(body, "&")
			x, y = strings.TrimSpace(x), strings.TrimSpace(y)
			if !ok || x == "" || y == "" {
				return nil, fmt.Errorf("write a transposition as: tr A & B")
			}
			out = append(out, Change{From: x, To: y}, Change{From: y, To: x})
		case "ch":
			// One "ch" can hold two or more changes: "ch A to B & A-4 to A".
			for _, pair := range strings.Split(body, "&") {
				from, to, ok := strings.Cut(pair, " to ")
				from, to = strings.TrimSpace(from), strings.TrimSpace(to)
				if !ok || from == "" || to == "" {
					return nil, fmt.Errorf("write a change as: ch A to B")
				}
				out = append(out, Change{From: from, To: to})
			}
		}
	}
	return out, nil
}
