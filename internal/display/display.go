package display

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/fatih/color"

	"git-branch-grouper-plugin/internal/config"
	"git-branch-grouper-plugin/internal/model"
	"git-branch-grouper-plugin/internal/palette"
)

const maxTreeDepth = 16

func PrintTree(w io.Writer, data model.BranchData, cfg config.Config, colored, recentFirst bool) error {
	out := bufio.NewWriter(w)
	if cfg.Format.MaxDepth == 0 {
		cfg.Format.MaxDepth = maxTreeDepth
	}
	if cfg.Format.GroupTitle == "" {
		cfg.Format.GroupTitle = "{group}/"
	}
	cache := make(map[string]*color.Color)
	paint := func(name string) *color.Color {
		if c := cache[name]; c != nil {
			return c
		}
		c, err := palette.Parse(name, colored)
		if err != nil {
			c, _ = palette.Parse("", colored)
		}
		cache[name] = c
		return c
	}
	marker := ""
	if cfg.Format.BranchMarker != "" {
		marker = paint(cfg.Colors["active_star"]).Sprint(terminalText(cfg.Format.BranchMarker) + " ")
	}
	groups := 0
	separate := func() error {
		groups++
		if cfg.Main.Sparse && groups > 1 {
			_, err := fmt.Fprintln(out)
			return err
		}
		return nil
	}
	simple := func(group string, branches []model.Branch) error {
		if len(branches) == 0 {
			return nil
		}
		if err := separate(); err != nil {
			return err
		}
		title := strings.ReplaceAll(cfg.Format.GroupPrefix, "{group}", group)
		if !cfg.Format.HideGroupHeaders {
			if _, err := fmt.Fprintln(out, paint(cfg.Colors[group]).Sprint(terminalText(title))); err != nil {
				return err
			}
		}
		return printSimple(out, branches, marker, cfg.Format.Indent, recentFirst)
	}

	rules := make(map[string]config.GroupRule, len(cfg.GroupRules))
	for _, rule := range cfg.GroupRules {
		rules[rule.ID] = rule
	}
	for _, key := range groupOrder(data, cfg.Branches.GroupOrder) {
		switch key {
		case model.DefaultGroup:
			if err := simple("default", data.DefaultBranches); err != nil {
				return err
			}
			continue
		case model.OtherGroup:
			if err := simple("other", data.OtherBranches); err != nil {
				return err
			}
			continue
		}

		rule := rules[key]
		groupColor := rule.Color
		if groupColor == "" {
			groupColor = cfg.Groups[key]
		}
		if groupColor == "" {
			groupColor = "cyan"
		}
		label := rule.Label
		if label == "" {
			label = key
		}
		if err := separate(); err != nil {
			return err
		}
		if !cfg.Format.HideGroupHeaders {
			title := strings.ReplaceAll(cfg.Format.GroupTitle, "{group}", label)
			if _, err := fmt.Fprintln(out, paint(groupColor).Sprint(terminalText(title))); err != nil {
				return err
			}
		}
		root := data.MainGroups[key]
		for _, child := range sortedKeys(root, recentFirst) {
			if err := printNode(out, root.Children[child], 1, groupColor, marker, cfg, paint, recentFirst); err != nil {
				return err
			}
		}
	}
	return out.Flush()
}

func printNode(out *bufio.Writer, node *model.Node, depth int, parentColor, marker string, cfg config.Config, paint func(string) *color.Color, recentFirst bool) error {
	indent := strings.Repeat(cfg.Format.Indent, depth)
	if depth == cfg.Format.MaxDepth {
		return printCompactBranches(out, node, nil, indent, parentColor, marker, cfg, paint, recentFirst)
	}
	nodeColor := cfg.Groups[node.Name]
	if nodeColor == "" {
		nodeColor = parentColor
	}
	c := paint(nodeColor)
	if node.IsBranch {
		active := ""
		if node.IsActive {
			active = marker
		}
		if _, err := fmt.Fprintln(out, indent+active+c.Sprint(terminalText(node.Name))); err != nil {
			return err
		}
	}
	if len(node.Children) > 0 {
		if _, err := fmt.Fprintln(out, indent+c.Sprint(terminalText(node.Name)+"/")); err != nil {
			return err
		}
		for _, child := range sortedKeys(node, recentFirst) {
			if err := printNode(out, node.Children[child], depth+1, nodeColor, marker, cfg, paint, recentFirst); err != nil {
				return err
			}
		}
	}
	return nil
}

func printCompactBranches(out *bufio.Writer, node *model.Node, prefix []byte, indent, parentColor, marker string, cfg config.Config, paint func(string) *color.Color, recentFirst bool) error {
	path := append(prefix, node.Name...)
	nodeColor := cfg.Groups[node.Name]
	if nodeColor == "" {
		nodeColor = parentColor
	}
	if node.IsBranch {
		active := ""
		if node.IsActive {
			active = marker
		}
		if _, err := fmt.Fprintln(out, indent+active+paint(nodeColor).Sprint(terminalText(string(path)))); err != nil {
			return err
		}
	}
	if len(node.Children) > 0 {
		path = append(path, '/')
		for _, key := range sortedKeys(node, recentFirst) {
			if err := printCompactBranches(out, node.Children[key], path, indent, nodeColor, marker, cfg, paint, recentFirst); err != nil {
				return err
			}
		}
	}
	return nil
}

func printSimple(out *bufio.Writer, branches []model.Branch, marker, indent string, recentFirst bool) error {
	ordered := slices.Clone(branches)
	slices.SortFunc(ordered, func(a, b model.Branch) int { return model.CompareBranches(a, b, recentFirst) })
	for _, branch := range ordered {
		prefix := indent
		if branch.Active {
			prefix += marker
		}
		if _, err := fmt.Fprintln(out, prefix+terminalText(branch.Name)); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys(node *model.Node, recent bool) []string {
	keys := slices.Collect(maps.Keys(node.Children))
	slices.SortFunc(keys, func(a, b string) int {
		if recent {
			left, right := node.Children[a].Latest, node.Children[b].Latest
			if !left.Equal(right) {
				return right.Compare(left)
			}
		}
		return strings.Compare(a, b)
	})
	return keys
}

func terminalText(name string) string {
	if strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return strconv.Quote(name)
	}
	return name
}
