package display

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"git-branch-grouper-plugin/internal/config"
	"git-branch-grouper-plugin/internal/model"
)

func makeNode(name string, isActive bool, children ...*model.Node) *model.Node {
	n := model.NewNode(name)
	n.IsActive = isActive
	n.IsBranch = len(children) == 0
	for _, c := range children {
		n.Children[c.Name] = c
	}
	return n
}

func defaultConfig() config.Config {
	return config.Config{
		Colors: map[string]string{
			"default":     "#FF3333",
			"other":       "#FBBF24",
			"active_star": "#b7ff32",
		},
		Groups: map[string]string{},
		Format: config.Format{
			GroupPrefix:  "[{group}]",
			Indent:       "    ",
			BranchMarker: "*",
		},
	}
}

func capture(fn func(io.Writer)) string {
	var buf bytes.Buffer
	fn(&buf)
	return buf.String()
}

func TestGetColorPrinterNamedColors(t *testing.T) {
	namedColors := []string{
		"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
		"hi-black", "hi-red", "hi-green", "hi-yellow", "hi-blue", "hi-magenta", "hi-cyan", "hi-white",
	}
	for _, name := range namedColors {
		c := getColorPrinter(name)
		if c == nil {
			t.Errorf("getColorPrinter(%q) returned nil", name)
		}
	}
}

func TestGetColorPrinterHex6(t *testing.T) {
	c := getColorPrinter("#FF8800")
	if c == nil {
		t.Fatal("getColorPrinter(#FF8800) returned nil")
	}
}

func TestGetColorPrinterHex3(t *testing.T) {
	c := getColorPrinter("#F00")
	if c == nil {
		t.Fatal("getColorPrinter(#F00) returned nil")
	}
}

func TestGetColorPrinterHexInvalid(t *testing.T) {
	c := getColorPrinter("#ZZZZZZ")
	if c == nil {
		t.Fatal("getColorPrinter(#ZZZZZZ) returned nil")
	}
}

func TestGetColorPrinter256Color(t *testing.T) {
	c := getColorPrinter("196")
	if c == nil {
		t.Fatal("getColorPrinter(196) returned nil")
	}
}

func TestGetColorPrinter256ColorOutOfRange(t *testing.T) {
	c := getColorPrinter("300")
	if c == nil {
		t.Fatal("getColorPrinter(300) returned nil")
	}
}

func TestGetColorPrinterUnknownFallback(t *testing.T) {
	c := getColorPrinter("notacolor")
	if c == nil {
		t.Fatal("getColorPrinter(notacolor) returned nil")
	}
}

func TestPrintResultsWithHexColor(t *testing.T) {
	cfg := defaultConfig()
	cfg.Groups["feat"] = "#FF8800"

	data := model.BranchData{
		MainGroups: map[string]*model.Node{
			"feat": makeNode("feat", false, makeNode("auth", false)),
		},
		DefaultBranches: []model.Branch{},
		OtherBranches:   []model.Branch{},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, cfg, false); err != nil {
			t.Fatal(err)
		}
	})

	if !strings.Contains(output, "feat/") {
		t.Errorf("expected feat/ in output, got:\n%s", output)
	}
}

func TestPrintResultsWith256Color(t *testing.T) {
	cfg := defaultConfig()
	cfg.Groups["fix"] = "196"

	data := model.BranchData{
		MainGroups: map[string]*model.Node{
			"fix": makeNode("fix", false, makeNode("bug", false)),
		},
		DefaultBranches: []model.Branch{},
		OtherBranches:   []model.Branch{},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, cfg, false); err != nil {
			t.Fatal(err)
		}
	})

	if !strings.Contains(output, "fix/") {
		t.Errorf("expected fix/ in output, got:\n%s", output)
	}
}

func TestPrintResultsDefaultFormat(t *testing.T) {
	data := model.BranchData{
		MainGroups: map[string]*model.Node{
			"feat": makeNode("feat", false,
				makeNode("login", true),
				makeNode("signup", false),
			),
		},
		DefaultBranches: []model.Branch{{Name: "main"}, {Name: "develop", Active: true}},
		OtherBranches:   []model.Branch{{Name: "random-branch"}},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, defaultConfig(), false); err != nil {
			t.Fatal(err)
		}
	})

	if !strings.Contains(output, "[default]") {
		t.Error("expected [default] header")
	}
	if !strings.Contains(output, "feat/") {
		t.Error("expected feat/ header (no brackets)")
	}
	if !strings.Contains(output, "[other]") {
		t.Error("expected [other] header")
	}
	if !strings.Contains(output, "* develop") {
		t.Error("expected '* develop' with star marker")
	}
	if !strings.Contains(output, "* login") {
		t.Error("expected '* login' with star marker")
	}
}

func TestPrintResultsGroupPrefixOnlyForSpecialGroups(t *testing.T) {
	cfg := defaultConfig()
	cfg.Format.GroupPrefix = "({group})"

	data := model.BranchData{
		MainGroups: map[string]*model.Node{
			"fix": makeNode("fix", false, makeNode("bug", false)),
		},
		DefaultBranches: []model.Branch{{Name: "main"}},
		OtherBranches:   []model.Branch{{Name: "random-branch"}},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, cfg, false); err != nil {
			t.Fatal(err)
		}
	})

	if !strings.Contains(output, "(default)") {
		t.Errorf("expected '(default)' in output, got:\n%s", output)
	}
	if !strings.Contains(output, "(other)") {
		t.Errorf("expected '(other)' in output, got:\n%s", output)
	}
	if !strings.Contains(output, "fix/") {
		t.Errorf("named group should be 'fix/' (no prefix), got:\n%s", output)
	}
	if strings.Contains(output, "(fix)") {
		t.Errorf("named group should NOT use group_prefix, got:\n%s", output)
	}
}

func TestPrintResultsCustomIndent(t *testing.T) {
	cfg := defaultConfig()
	cfg.Format.Indent = "\t"

	data := model.BranchData{
		MainGroups: map[string]*model.Node{
			"feat": makeNode("feat", false, makeNode("auth", false)),
		},
		DefaultBranches: []model.Branch{},
		OtherBranches:   []model.Branch{},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, cfg, false); err != nil {
			t.Fatal(err)
		}
	})

	if !strings.Contains(output, "\tauth") {
		t.Errorf("expected tab-indented 'auth', got:\n%s", output)
	}
}

func TestPrintResultsCustomMarker(t *testing.T) {
	cfg := defaultConfig()
	cfg.Format.BranchMarker = ">"

	data := model.BranchData{
		MainGroups:      map[string]*model.Node{},
		DefaultBranches: []model.Branch{{Name: "main", Active: true}},
		OtherBranches:   []model.Branch{},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, cfg, false); err != nil {
			t.Fatal(err)
		}
	})

	if !strings.Contains(output, "> main") {
		t.Errorf("expected '> main' with custom marker, got:\n%s", output)
	}
	if strings.Contains(output, "* main") {
		t.Errorf("should not contain default '*' marker, got:\n%s", output)
	}
}

func TestPrintResultsNoBlankLinesWithoutSparse(t *testing.T) {
	data := model.BranchData{
		MainGroups: map[string]*model.Node{
			"feat": makeNode("feat", false, makeNode("auth", false)),
			"fix":  makeNode("fix", false, makeNode("bug", false)),
		},
		DefaultBranches: []model.Branch{{Name: "main"}},
		OtherBranches:   []model.Branch{{Name: "misc"}},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, defaultConfig(), false); err != nil {
			t.Fatal(err)
		}
	})

	output = strings.TrimRight(output, "\n")
	lines := strings.Split(output, "\n")
	blankCount := 0
	for _, line := range lines {
		if line == "" {
			blankCount++
		}
	}

	if blankCount != 0 {
		t.Errorf("expected 0 blank lines without sparse, got %d in:\n%s", blankCount, output)
	}
}

func TestPrintResultsBlankLinesWithSparse(t *testing.T) {
	cfg := defaultConfig()
	cfg.Main.Sparse = true

	data := model.BranchData{
		MainGroups: map[string]*model.Node{
			"feat": makeNode("feat", false, makeNode("auth", false)),
			"fix":  makeNode("fix", false, makeNode("bug", false)),
		},
		DefaultBranches: []model.Branch{{Name: "main"}},
		OtherBranches:   []model.Branch{{Name: "misc"}},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, cfg, false); err != nil {
			t.Fatal(err)
		}
	})

	output = strings.TrimRight(output, "\n")
	lines := strings.Split(output, "\n")
	blankCount := 0
	for _, line := range lines {
		if line == "" {
			blankCount++
		}
	}

	if blankCount < 3 {
		t.Errorf("expected at least 3 blank lines with sparse (between 4 sections), got %d in:\n%s", blankCount, output)
	}
}

func TestPrintResultsNoColorMode(t *testing.T) {
	cfg := defaultConfig()
	cfg.Groups["feat"] = "red"

	data := model.BranchData{
		MainGroups: map[string]*model.Node{
			"feat": makeNode("feat", false, makeNode("auth", true)),
		},
		DefaultBranches: []model.Branch{{Name: "main"}},
		OtherBranches:   []model.Branch{{Name: "misc"}},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, cfg, false); err != nil {
			t.Fatal(err)
		}
	})

	if strings.Contains(output, "\x1b[") {
		t.Errorf("output should not contain ANSI escape codes when NoColor is set, got:\n%s", output)
	}
	if !strings.Contains(output, "[default]") {
		t.Error("expected [default] header")
	}
	if !strings.Contains(output, "feat/") {
		t.Error("expected feat/ header")
	}
	if !strings.Contains(output, "* auth") {
		t.Error("expected '* auth' with star marker")
	}
}

func TestPrintResultsEmptyOtherGroupHidden(t *testing.T) {
	data := model.BranchData{
		MainGroups: map[string]*model.Node{
			"feat": makeNode("feat", false, makeNode("auth", false)),
		},
		DefaultBranches: []model.Branch{{Name: "main"}},
		OtherBranches:   []model.Branch{},
	}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, defaultConfig(), false); err != nil {
			t.Fatal(err)
		}
	})

	if strings.Contains(output, "other") {
		t.Errorf("[other] group should not appear when OtherBranches is empty, got:\n%s", output)
	}
	if !strings.Contains(output, "[default]") {
		t.Error("expected [default] header")
	}
	if !strings.Contains(output, "feat/") {
		t.Error("expected feat/ header")
	}
}

func TestPrintTreeCompactsDeepBranchPaths(t *testing.T) {
	const depth = 1024
	tip := makeNode("level", false, makeNode("beta", false), makeNode("alpha", true))
	for range depth - 1 {
		tip = makeNode("level", false, tip)
	}
	root := makeNode("deep", false, tip)
	data := model.BranchData{MainGroups: map[string]*model.Node{"deep": root}}

	output := capture(func(w io.Writer) {
		if err := PrintTree(w, data, defaultConfig(), false); err != nil {
			t.Fatal(err)
		}
	})
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	if got, want := len(lines), maxTreeDepth+2; got != want {
		t.Fatalf("printed %d lines, want %d", got, want)
	}
	bound := 2*depth*len("level/") + 1024
	if len(output) > bound {
		t.Fatalf("printed %d bytes, want at most %d", len(output), bound)
	}
	indent := strings.Repeat("    ", maxTreeDepth)
	tail := strings.Repeat("level/", depth-maxTreeDepth+1)
	if lines[maxTreeDepth] != indent+"* "+tail+"alpha" ||
		lines[maxTreeDepth+1] != indent+tail+"beta" {
		t.Fatal("compact lines did not preserve both paths, ordering, indentation, and the active marker")
	}
}

func TestPrintTreeReturnsWriterError(t *testing.T) {
	writeError := errors.New("terminal closed")
	data := model.BranchData{OtherBranches: []model.Branch{{Name: "branch"}}}
	if err := PrintTree(testErrorWriter{writeError}, data, defaultConfig(), false); !errors.Is(err, writeError) {
		t.Fatalf("PrintTree error = %v, want %v", err, writeError)
	}
}

type testErrorWriter struct{ err error }

func (w testErrorWriter) Write([]byte) (int, error) { return 0, w.err }
