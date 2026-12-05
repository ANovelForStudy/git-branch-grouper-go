package display

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/fatih/color"

	"git-branch-grouper-plugin/internal/config"
	"git-branch-grouper-plugin/internal/model"
)

const maxTreeDepth = 16

func PrintTree(w io.Writer, data model.BranchData, cfg config.Config, colored bool) error {
	out := bufio.NewWriter(w)
	paint := func(name string) *color.Color {
		c := getColorPrinter(name)
		if colored {
			c.EnableColor()
		} else {
			c.DisableColor()
		}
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
	simple := func(group string, branches []string) error {
		if len(branches) == 0 {
			return nil
		}
		if err := separate(); err != nil {
			return err
		}
		title := strings.ReplaceAll(cfg.Format.GroupPrefix, "{group}", group)
		if _, err := fmt.Fprintln(out, paint(cfg.Colors[group]).Sprint(terminalText(title))); err != nil {
			return err
		}
		return printSimple(out, branches, marker, cfg.Format.Indent)
	}

	if err := simple("default", data.DefaultBranches); err != nil {
		return err
	}
	keys := make([]string, 0, len(data.MainGroups))
	for key := range data.MainGroups {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		groupColor := cfg.Groups[key]
		if groupColor == "" {
			groupColor = "cyan"
		}
		if err := separate(); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(out, paint(groupColor).Sprint(terminalText(key)+"/")); err != nil {
			return err
		}
		root := data.MainGroups[key]
		for _, child := range sortedKeys(root) {
			if err := printNode(out, root.Children[child], 1, groupColor, marker, cfg, paint); err != nil {
				return err
			}
		}
	}
	if err := simple("other", data.OtherBranches); err != nil {
		return err
	}
	return out.Flush()
}

func printNode(out *bufio.Writer, node *model.Node, depth int, parentColor, marker string, cfg config.Config, paint func(string) *color.Color) error {
	indent := strings.Repeat(cfg.Format.Indent, depth)
	if depth == maxTreeDepth {
		return printCompactBranches(out, node, nil, indent, parentColor, marker, cfg, paint)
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
		for _, child := range sortedKeys(node) {
			if err := printNode(out, node.Children[child], depth+1, nodeColor, marker, cfg, paint); err != nil {
				return err
			}
		}
	}
	return nil
}

func printCompactBranches(out *bufio.Writer, node *model.Node, prefix []byte, indent, parentColor, marker string, cfg config.Config, paint func(string) *color.Color) error {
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
		for _, key := range sortedKeys(node) {
			if err := printCompactBranches(out, node.Children[key], path, indent, nodeColor, marker, cfg, paint); err != nil {
				return err
			}
		}
	}
	return nil
}

func printSimple(out *bufio.Writer, branches []string, marker, indent string) error {
	names := slices.Clone(branches)
	slices.SortFunc(names, func(a, b string) int {
		return strings.Compare(strings.TrimPrefix(a, "* "), strings.TrimPrefix(b, "* "))
	})
	for _, text := range names {
		name, active := strings.CutPrefix(text, "* ")
		prefix := indent
		if active {
			prefix += marker
		}
		if _, err := fmt.Fprintln(out, prefix+terminalText(name)); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys(node *model.Node) []string {
	keys := slices.Clone(node.SubKeys)
	slices.Sort(keys)
	return keys
}

func terminalText(name string) string {
	if strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return strconv.Quote(name)
	}
	return name
}

func getColorPrinter(colorName string) *color.Color {
	switch strings.ToLower(colorName) {
	case "black":
		return color.New(color.FgBlack)
	case "red":
		return color.New(color.FgRed)
	case "green":
		return color.New(color.FgGreen)
	case "yellow":
		return color.New(color.FgYellow)
	case "blue":
		return color.New(color.FgBlue)
	case "magenta":
		return color.New(color.FgMagenta)
	case "cyan":
		return color.New(color.FgCyan)
	case "white":
		return color.New(color.FgWhite)
	case "hi-black":
		return color.New(color.FgHiBlack)
	case "hi-red":
		return color.New(color.FgHiRed)
	case "hi-green":
		return color.New(color.FgHiGreen)
	case "hi-yellow":
		return color.New(color.FgHiYellow)
	case "hi-blue":
		return color.New(color.FgHiBlue)
	case "hi-magenta":
		return color.New(color.FgHiMagenta)
	case "hi-cyan":
		return color.New(color.FgHiCyan)
	case "hi-white":
		return color.New(color.FgHiWhite)
	default:
		return parseExtendedColor(colorName)
	}
}

func parseExtendedColor(s string) *color.Color {
	s = strings.TrimSpace(s)

	if strings.HasPrefix(s, "#") {
		if c, ok := parseHexColor(s); ok {
			return c
		}
		return color.New(color.FgWhite)
	}

	if code, err := strconv.Atoi(s); err == nil && code >= 0 && code <= 255 {
		return color.New(color.Attribute(38), color.Attribute(5), color.Attribute(code))
	}

	return color.New(color.FgWhite)
}

func parseHexColor(hex string) (*color.Color, bool) {
	hex = strings.TrimPrefix(hex, "#")

	switch len(hex) {
	case 6:
		r, err1 := strconv.ParseInt(hex[0:2], 16, 32)
		g, err2 := strconv.ParseInt(hex[2:4], 16, 32)
		b, err3 := strconv.ParseInt(hex[4:6], 16, 32)
		if err1 != nil || err2 != nil || err3 != nil {
			return nil, false
		}
		return color.RGB(int(r), int(g), int(b)), true
	case 3:
		r, err1 := strconv.ParseInt(string(hex[0])+string(hex[0]), 16, 32)
		g, err2 := strconv.ParseInt(string(hex[1])+string(hex[1]), 16, 32)
		b, err3 := strconv.ParseInt(string(hex[2])+string(hex[2]), 16, 32)
		if err1 != nil || err2 != nil || err3 != nil {
			return nil, false
		}
		return color.RGB(int(r), int(g), int(b)), true
	default:
		return nil, false
	}
}
