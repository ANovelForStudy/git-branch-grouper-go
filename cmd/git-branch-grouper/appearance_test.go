package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIThemeOptions(t *testing.T) {
	repo := branchFixture(t, 1)
	path := filepath.Join(repo, "theme.toml")
	if err := os.WriteFile(path, []byte(`
[groups]
backup = "none"

[colors]
active_star = "none"

[format]
group_title = "{group} branches"
indent = "  "
max_depth = 1

[profiles.titles-off.format]
hide_group_headers = true

[profiles.invalid.format]
max_depth = 65
`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, diagnostics bytes.Buffer
	args := []string{"--repo", repo, "--config", path, "-i", "backup", "--color", "always"}
	if status := run(args, &out, &diagnostics); status != 0 || out.String() != "backup branches\n  * v2/branch-0000\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
	out.Reset()
	if status := run(append(args, "--profile", "titles-off"), &out, &diagnostics); status != 0 || out.String() != "  * v2/branch-0000\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
	out.Reset()
	if status := run(append(args, "--profile", "invalid"), &out, &diagnostics); status != 1 ||
		out.Len() != 0 || !strings.Contains(diagnostics.String(), "format.max_depth") {
		t.Fatalf("exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
}
