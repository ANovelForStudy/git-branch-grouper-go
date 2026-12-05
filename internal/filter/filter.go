package filter

import (
	"strings"

	"git-branch-grouper-plugin/internal/model"
)

func ParsePrefixList(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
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

	for groupName, srcNode := range data.MainGroups {
		inInclude := includeTree[groupName] != nil
		inExcludeFull := excludeTree[groupName] != nil && len(excludeTree[groupName]) == 0

		if len(includeList) > 0 && !inInclude {
			continue
		}

		if inExcludeFull && !inInclude {
			continue
		}

		hasSubInclude := inInclude && len(includeTree[groupName]) > 0
		hasSubExclude := excludeTree[groupName] != nil && len(excludeTree[groupName]) > 0

		if hasSubInclude {
			result := copyIncludedSubtree(srcNode, includeTree[groupName])
			if len(result.Children) > 0 {
				filtered.MainGroups[groupName] = result
			}
		} else if hasSubExclude {
			result := copyFilteredSubtree(srcNode, excludeTree[groupName])
			if len(result.Children) > 0 {
				filtered.MainGroups[groupName] = result
			}
		} else {
			result := model.NewNode(srcNode.Name)
			result.IsActive = srcNode.IsActive
			copySubtree(result, srcNode)
			filtered.MainGroups[groupName] = result
		}
	}

	return filtered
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

func copySubtree(dst, src *model.Node) {
	for _, key := range src.SubKeys {
		dst.Children[key] = copyFilteredSubtree(src.Children[key], nil)
		dst.SubKeys = append(dst.SubKeys, key)
	}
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
