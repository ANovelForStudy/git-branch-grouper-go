package filter

import (
	"slices"
	"strings"

	"git-branch-grouper-plugin/internal/model"
)

func ParsePrefixList(raw string) []string {
	var result []string
	for raw != "" {
		item, rest, more := strings.Cut(raw, ",")
		for more && strings.HasSuffix(item, `\`) {
			next, remainder, found := strings.Cut(rest, ",")
			item = strings.TrimSuffix(item, `\`) + "," + next
			rest, more = remainder, found
		}
		if item = strings.Trim(item, " \t\r\n"); item != "" {
			if item != "/" && !strings.HasSuffix(item, "//") {
				item = strings.TrimSuffix(item, "/")
			}
			result = append(result, item)
		}
		raw = rest
	}
	return result
}

func Apply(data model.BranchData, includeList, excludeList []string) model.BranchData {
	if len(includeList) == 0 && len(excludeList) == 0 {
		return data
	}

	includeTree := buildFilterTree(includeList)
	excludeTree := buildFilterTree(excludeList)

	filtered := model.BranchData{
		MainGroups: make(map[string]*model.Node),
	}

	for name, source := range data.MainGroups {
		include, included := includeTree[name]
		exclude, excluded := excludeTree[name]
		if (len(includeList) > 0 && !included) || (excluded && len(exclude) == 0) {
			continue
		}

		var result *model.Node
		if len(include) > 0 {
			result = copyIncludedSubtree(source, include)
			if len(exclude) > 0 {
				result = copyFilteredSubtree(result, exclude)
			}
		} else {
			result = copyFilteredSubtree(source, exclude)
		}
		if len(result.Children) > 0 {
			filtered.MainGroups[name] = result
		}
	}

	filtered.DefaultBranches = filterSimple(data.DefaultBranches, "[default]", includeList, excludeList)
	filtered.OtherBranches = filterSimple(data.OtherBranches, "[other]", includeList, excludeList)
	return filtered
}

func filterSimple(branches []string, group string, include, exclude []string) []string {
	var matched []string
	for _, branch := range branches {
		name := strings.TrimPrefix(branch, "* ")
		if (len(include) == 0 || slices.Contains(include, group) || slices.Contains(include, name)) &&
			!slices.Contains(exclude, group) && !slices.Contains(exclude, name) {
			matched = append(matched, branch)
		}
	}
	return matched
}

func buildFilterTree(filterList []string) map[string][]string {
	if len(filterList) == 0 {
		return nil
	}
	tree := make(map[string][]string)
	for _, f := range filterList {
		key, path, nested := strings.Cut(f, "/")
		if !nested {
			tree[key] = []string{}
		} else if paths, exists := tree[key]; !exists || len(paths) > 0 {
			tree[key] = append(paths, path)
		}
	}
	return tree
}

func copyIncludedSubtree(src *model.Node, includePaths []string) *model.Node {
	result := model.NewNode(src.Name)
	includes := buildFilterTree(includePaths)
	for _, key := range src.SubKeys {
		paths, included := includes[key]
		if !included {
			continue
		}

		source := src.Children[key]
		var child *model.Node
		if len(paths) == 0 {
			child = copyFilteredSubtree(source, nil)
		} else {
			child = copyIncludedSubtree(source, paths)
		}
		if child.IsBranch || len(child.Children) > 0 {
			result.Children[key] = child
			result.SubKeys = append(result.SubKeys, key)
		}
	}
	return result
}

func copyFilteredSubtree(src *model.Node, excludePaths []string) *model.Node {
	result := model.NewNode(src.Name)
	result.IsBranch = src.IsBranch
	result.IsActive = src.IsActive

	excludes := buildFilterTree(excludePaths)
	for _, key := range src.SubKeys {
		paths, excluded := excludes[key]
		if excluded && len(paths) == 0 {
			continue
		}

		child := copyFilteredSubtree(src.Children[key], paths)
		if child.IsBranch || len(child.Children) > 0 {
			result.Children[key] = child
			result.SubKeys = append(result.SubKeys, key)
		}
	}

	return result
}

func FindMatchingChild(node *model.Node, subPath string) *model.Node {
	parts := strings.Split(subPath, "/")
	curr := node
	for _, part := range parts {
		child, exists := curr.Children[part]
		if !exists {
			return nil
		}
		curr = child
	}
	return curr
}
