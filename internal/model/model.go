package model

import (
	"slices"
	"strings"
	"time"
)

const (
	DefaultGroup = "[default]"
	OtherGroup   = "[other]"
)

type Branch struct {
	Name    string    `json:"name"`
	Active  bool      `json:"active"`
	Group   string    `json:"-"`
	Updated time.Time `json:"-"`
}

func GroupFor(name string) string {
	if prefix, _, grouped := strings.Cut(name, "/"); grouped {
		return prefix
	}
	if slices.Contains([]string{"develop", "main", "master"}, name) {
		return DefaultGroup
	}
	return OtherGroup
}

type Node struct {
	Name     string
	IsBranch bool
	IsActive bool
	Children map[string]*Node
	Latest   time.Time
}

type BranchData struct {
	MainGroups      map[string]*Node
	DefaultBranches []Branch
	OtherBranches   []Branch
}

func NewNode(name string) *Node {
	return &Node{Name: name, Children: make(map[string]*Node)}
}

func BuildTree(branches []Branch) BranchData {
	data := BranchData{MainGroups: make(map[string]*Node)}
	for _, branch := range branches {
		switch branch.Group {
		case DefaultGroup:
			data.DefaultBranches = append(data.DefaultBranches, branch)
		case OtherGroup:
			data.OtherBranches = append(data.OtherBranches, branch)
		default:
			node := data.MainGroups[branch.Group]
			if node == nil {
				node = NewNode(branch.Group)
				data.MainGroups[branch.Group] = node
			}
			path := strings.TrimPrefix(branch.Name, branch.Group+"/")
			for part := range strings.SplitSeq(path, "/") {
				child := node.Children[part]
				if child == nil {
					child = NewNode(part)
					node.Children[part] = child
				}
				if branch.Updated.After(child.Latest) {
					child.Latest = branch.Updated
				}
				node = child
			}
			node.IsBranch = true
			node.IsActive = branch.Active
		}
	}
	return data
}

func CompareBranches(a, b Branch, recent bool) int {
	if recent && !a.Updated.Equal(b.Updated) {
		return b.Updated.Compare(a.Updated)
	}
	return strings.Compare(a.Name, b.Name)
}
