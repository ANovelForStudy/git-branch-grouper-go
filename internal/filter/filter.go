package filter

import (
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

func Apply(branches []model.Branch, include, exclude []string) []model.Branch {
	if len(include) == 0 && len(exclude) == 0 {
		return branches
	}
	included := newSelectors(include)
	excluded := newSelectors(exclude)
	var selected []model.Branch
	for _, branch := range branches {
		if (len(include) == 0 || included.matches(branch)) && !excluded.matches(branch) {
			selected = append(selected, branch)
		}
	}
	return selected
}

type selectors struct {
	paths  map[string]struct{}
	groups map[string]struct{}
}

func newSelectors(list []string) selectors {
	if len(list) == 0 {
		return selectors{}
	}
	s := selectors{
		paths:  make(map[string]struct{}, len(list)),
		groups: make(map[string]struct{}),
	}
	for _, item := range list {
		switch {
		case item == model.DefaultGroup || item == model.OtherGroup:
			s.groups[item] = struct{}{}
		case strings.HasPrefix(item, "[") && strings.HasSuffix(item, "]"):
			s.groups[item[1:len(item)-1]] = struct{}{}
		default:
			s.paths[item] = struct{}{}
		}
	}
	return s
}

func (s selectors) matches(branch model.Branch) bool {
	if _, ok := s.groups[branch.Group]; ok {
		return true
	}
	if len(s.paths) == 0 {
		return false
	}
	for path := branch.Name; ; {
		if _, ok := s.paths[path]; ok {
			return true
		}
		slash := strings.LastIndexByte(path, '/')
		if slash < 0 {
			return false
		}
		path = path[:slash]
	}
}
