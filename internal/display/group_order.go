package display

import (
	"maps"
	"slices"

	"git-branch-grouper-plugin/internal/model"
)

func groupOrder(data model.BranchData, preferred []string) []string {
	groups := slices.Sorted(maps.Keys(data.MainGroups))
	if len(data.DefaultBranches) > 0 {
		groups = append([]string{model.DefaultGroup}, groups...)
	}
	if len(data.OtherBranches) > 0 {
		groups = append(groups, model.OtherGroup)
	}
	if len(preferred) == 0 {
		return groups
	}

	remaining := make(map[string]bool, len(groups))
	for _, group := range groups {
		remaining[group] = true
	}
	ordered := make([]string, 0, len(groups))
	for _, group := range preferred {
		if remaining[group] {
			ordered = append(ordered, group)
			delete(remaining, group)
		}
	}
	for _, group := range groups {
		if remaining[group] {
			ordered = append(ordered, group)
		}
	}
	return ordered
}
