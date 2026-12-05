package config

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"

	"git-branch-grouper-plugin/internal/model"
	"git-branch-grouper-plugin/internal/palette"
)

type BranchGrouping struct {
	Default    []string `toml:"default"`
	GroupOrder []string `toml:"group_order"`
}

type GroupRule struct {
	ID       string   `toml:"id"`
	Label    string   `toml:"label"`
	Color    string   `toml:"color"`
	Names    []string `toml:"names"`
	Prefixes []string `toml:"prefixes"`
	Globs    []string `toml:"globs"`
}

func (cfg Config) AssignGroups(branches []model.Branch) {
	for i := range branches {
		name := branches[i].Name
		branches[i].Group = cfg.groupFor(name)
	}
}

func (cfg Config) groupFor(name string) string {
	for _, rule := range cfg.GroupRules {
		if rule.matches(name) {
			return rule.ID
		}
	}
	return model.GroupFor(name, cfg.Branches.Default)
}

func (rule GroupRule) matches(name string) bool {
	if slices.Contains(rule.Names, name) {
		return true
	}
	for _, prefix := range rule.Prefixes {
		if name == prefix || strings.HasPrefix(name, prefix+"/") {
			return true
		}
	}
	for _, pattern := range rule.Globs {
		if matched, _ := path.Match(pattern, name); matched {
			return true
		}
	}
	return false
}

func (cfg *Config) validateGrouping() error {
	ids := make(map[string]bool)
	for i := range cfg.GroupRules {
		rule := &cfg.GroupRules[i]
		if rule.ID == "" || rule.ID == "default" || rule.ID == "other" ||
			strings.ContainsAny(rule.ID, "/\\,[]") || strings.ContainsFunc(rule.ID, unicode.IsSpace) ||
			strings.ContainsFunc(rule.ID, unicode.IsControl) {
			return fmt.Errorf("invalid group rule id %q", rule.ID)
		}
		if ids[rule.ID] {
			return fmt.Errorf("duplicate group rule id %q", rule.ID)
		}
		ids[rule.ID] = true
		if _, err := palette.Parse(rule.Color, false); err != nil {
			return fmt.Errorf("group rule %q: %w", rule.ID, err)
		}
		if len(rule.Names)+len(rule.Prefixes)+len(rule.Globs) == 0 {
			return fmt.Errorf("group rule %q needs a name, prefix, or glob", rule.ID)
		}
		for j, prefix := range rule.Prefixes {
			prefix = strings.TrimSuffix(prefix, "/")
			if prefix == "" || strings.HasPrefix(prefix, "/") || strings.HasSuffix(prefix, "/") || strings.Contains(prefix, "//") {
				return fmt.Errorf("invalid prefix %q in group rule %q", rule.Prefixes[j], rule.ID)
			}
			rule.Prefixes[j] = prefix
		}
		for _, name := range rule.Names {
			if name == "" {
				return fmt.Errorf("empty branch name in group rule %q", rule.ID)
			}
		}
		for _, pattern := range rule.Globs {
			if _, err := path.Match(pattern, ""); err != nil || pattern == "" {
				return fmt.Errorf("invalid glob %q in group rule %q", pattern, rule.ID)
			}
		}
	}
	return nil
}
