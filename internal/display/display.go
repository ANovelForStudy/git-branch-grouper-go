package display

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/fatih/color"

	"git-branch-grouper-plugin/internal/config"
	"git-branch-grouper-plugin/internal/model"
)

func PrintResults(w io.Writer, data model.BranchData, cfg config.Config, hasFilter bool) error {
	out := bufio.NewWriter(w)
	star := getColorPrinter(cfg.Colors["active_star"]).Sprint("* ")

	if !hasFilter {
		printSimpleGroup(out, "[default]", data.DefaultBranches, cfg.Colors["default"], star, cfg.Main.Sparse)
	}

	groupNames := make([]string, 0, len(data.MainGroups))
	for name := range data.MainGroups {
		groupNames = append(groupNames, name)
	}
	sort.Strings(groupNames)

	for _, groupName := range groupNames {
		groupColor := cfg.Groups[groupName]
		if groupColor == "" {
			groupColor = "cyan"
		}

		fmt.Fprintln(out, getColorPrinter(groupColor).Sprint(terminalText(groupName)+"/"))
		root := data.MainGroups[groupName]
		sort.Strings(root.SubKeys)
		for _, key := range root.SubKeys {
			printNode(out, root.Children[key], 1, groupColor, star, cfg)
		}
		if cfg.Main.Sparse {
			fmt.Fprintln(out)
		}
	}

	if !hasFilter {
		printSimpleGroup(out, "[other]", data.OtherBranches, cfg.Colors["other"], star, cfg.Main.Sparse)
	}

	// bufio retains the first write failure and reports it from Flush.
	return out.Flush()
}

func printNode(out *bufio.Writer, node *model.Node, depth int, parentColor, star string, cfg config.Config) {
	indent := strings.Repeat("    ", depth)
	nodeColor := cfg.Groups[node.Name]
	if nodeColor == "" {
		nodeColor = parentColor
	}
	paint := getColorPrinter(nodeColor)

	if node.IsBranch {
		marker := ""
		if node.IsActive {
			marker = star
		}
		fmt.Fprintln(out, indent+marker+paint.Sprint(terminalText(node.Name)))
	}
	if len(node.Children) == 0 {
		return
	}

	fmt.Fprintln(out, indent+paint.Sprint(terminalText(node.Name)+"/"))
	sort.Strings(node.SubKeys)
	for _, key := range node.SubKeys {
		printNode(out, node.Children[key], depth+1, nodeColor, star, cfg)
	}
}

func printSimpleGroup(out *bufio.Writer, title string, branches []string, titleColor, star string, sparse bool) {
	fmt.Fprintln(out, getColorPrinter(titleColor).Sprint(title))

	sort.Slice(branches, func(i, j int) bool {
		return strings.TrimPrefix(branches[i], "* ") < strings.TrimPrefix(branches[j], "* ")
	})
	for _, branch := range branches {
		name, active := strings.CutPrefix(branch, "* ")
		marker := ""
		if active {
			marker = star
		}
		fmt.Fprintln(out, "    "+marker+terminalText(name))
	}
	if sparse {
		fmt.Fprintln(out)
	}
}

func terminalText(name string) string {
	if strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return strconv.Quote(name)
	}
	return name
}

func getColorPrinter(colorName string) *color.Color {
	switch strings.ToLower(colorName) {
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
		return color.New(color.FgWhite)
	}
}
