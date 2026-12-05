package display

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"git-branch-grouper-plugin/internal/model"
)

func PrintList(w io.Writer, branches []model.Branch, asJSON, recent bool) error {
	ordered := append(make([]model.Branch, 0, len(branches)), branches...)
	slices.SortFunc(ordered, func(a, b model.Branch) int { return model.CompareBranches(a, b, recent) })
	if asJSON {
		return json.NewEncoder(w).Encode(ordered)
	}
	out := bufio.NewWriter(w)
	for _, branch := range ordered {
		if _, err := fmt.Fprintln(out, branch.Name); err != nil {
			return err
		}
	}
	return out.Flush()
}
