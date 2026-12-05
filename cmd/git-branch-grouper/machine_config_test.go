package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListFormatsIgnoreAppearance(t *testing.T) {
	repo := branchFixture(t, 1)
	file := filepath.Join(repo, "machine.toml")
	if err := os.WriteFile(file, []byte(`
default_profile = "selection"

[[group_rules]]
id = "review"
names = ["scratch"]
color = 1000

[format]
indent = true

[profiles.selection.branches]
default = ["main"]

[profiles.selection.colors]
default = "bad-color"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	base := []string{"--repo", repo, "--config", file, "-i", "[review],[default]"}
	for format, want := range map[string]string{
		"plain": "main\nscratch\n",
		"json":  "[{\"name\":\"main\",\"active\":false},{\"name\":\"scratch\",\"active\":false}]\n",
	} {
		var out, diagnostics bytes.Buffer
		if status := run(append(base, "--format", format), &out, &diagnostics); status != 0 || out.String() != want {
			t.Fatalf("%s: exit %d, stdout %q, stderr %q", format, status, &out, &diagnostics)
		}
	}
	var out, diagnostics bytes.Buffer
	if status := run(base, &out, &diagnostics); status != 1 || !strings.Contains(diagnostics.String(), "config") {
		t.Fatalf("tree must validate appearance: exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
}
