package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"git-branch-grouper-plugin/internal/palette"
)

func (cfg Config) validateAppearance() error {
	if cfg.Format.MaxDepth < 0 || cfg.Format.MaxDepth > 64 {
		return fmt.Errorf("format.max_depth must be between 0 and 64")
	}
	if utf8.RuneCountInString(cfg.Format.Indent) > 32 || strings.ContainsFunc(cfg.Format.Indent, func(r rune) bool {
		return r != '\t' && unicode.IsControl(r)
	}) {
		return fmt.Errorf("format.indent must contain at most 32 characters and may only use tabs as control characters")
	}
	for _, key := range slices.Sorted(maps.Keys(cfg.Colors)) {
		if _, err := palette.Parse(cfg.Colors[key], false); err != nil {
			return fmt.Errorf("colors.%s: %w", key, err)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(cfg.Groups)) {
		if _, err := palette.Parse(cfg.Groups[key], false); err != nil {
			return fmt.Errorf("groups.%s: %w", key, err)
		}
	}
	for _, rule := range cfg.GroupRules {
		if _, err := palette.Parse(rule.Color, false); err != nil {
			return fmt.Errorf("group rule %q: %w", rule.ID, err)
		}
	}
	return nil
}
