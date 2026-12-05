package display

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"git-branch-grouper-plugin/internal/model"
)

type branch struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

func PrintList(w io.Writer, data model.BranchData, asJSON bool) error {
	branches := make([]branch, 0)
	for _, group := range [][]string{data.DefaultBranches, data.OtherBranches} {
		for _, text := range group {
			name, active := strings.CutPrefix(text, "* ")
			branches = append(branches, branch{Name: name, Active: active})
		}
	}
	var appendTree func(*model.Node, string)
	appendTree = func(node *model.Node, path string) {
		if node.IsBranch {
			branches = append(branches, branch{Name: path, Active: node.IsActive})
		}
		for key, child := range node.Children {
			appendTree(child, path+"/"+key)
		}
	}
	for key, node := range data.MainGroups {
		appendTree(node, key)
	}
	slices.SortFunc(branches, func(a, b branch) int { return strings.Compare(a.Name, b.Name) })
	if asJSON {
		return json.NewEncoder(w).Encode(branches)
	}
	out := bufio.NewWriter(w)
	for _, branch := range branches {
		fmt.Fprintln(out, branch.Name)
	}
	return out.Flush()
}
