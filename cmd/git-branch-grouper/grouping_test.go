package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLICustomGroups(t *testing.T) {
	repo := branchFixture(t, 3)
	config := filepath.Join(repo, "groups.toml")
	if err := os.WriteFile(config, []byte(`
[branches]
default = ["scratch"]
group_order = ["review", "[default]", "archive"]

[[group_rules]]
id = "review"
label = "Ready for review"
names = ["backup/v2/branch-0000"]
color = "hi-cyan"

[[group_rules]]
id = "archive"
prefixes = ["backup/"]

[[group_rules]]
id = "old"
globs = ["scratch,*"]

[profiles.original.branches]
default = ["main"]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"--repo", repo, "--config", config, "--no-color"}
	var out, diagnostics bytes.Buffer
	if status := run(args, &out, &diagnostics); status != 0 {
		t.Fatalf("exit %d: %s", status, &diagnostics)
	}
	parts := []string{"Ready for review/", "[default]", "archive/"}
	text := out.String()
	previous := -1
	for _, label := range parts {
		pos := strings.Index(text, label)
		if pos <= previous {
			t.Fatalf("group %q missing or out of order:\n%s", label, text)
		}
		previous = pos
	}
	if !strings.Contains(text, "    scratch\n") || !strings.Contains(text, "    scratch,old\n") {
		t.Fatalf("expected reclassified branches:\n%s", text)
	}
	out.Reset()
	diagnostics.Reset()
	if status := run(append(args, "--format", "plain", "-i", "[review],[old]", "-e", "scratch\\,old"), &out, &diagnostics); status != 0 || out.String() != "backup/v2/branch-0000\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
	out.Reset()
	if status := run(append(args, "--format", "plain", "--profile", "original", "-i", "[default]"), &out, &diagnostics); status != 0 || out.String() != "main\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
}
