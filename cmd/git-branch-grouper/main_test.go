package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gogit "github.com/go-git/go-git/v6"
)

func TestCLI(t *testing.T) {
	repo := branchFixture(t, 3)
	tests := []struct {
		name, output, errorText string
		args                    []string
		status                  int
	}{
		{
			name:   "plain with repeatable filters",
			args:   []string{"-i", "[default]", "--include", "[other],backup/v2", "--exclude", "main,backup/v2/branch-0000,scratch\\,old", "-e", "backup/v2/branch-0002", "--format", "plain"},
			output: "backup/v2/branch-0001\nscratch\n",
		},
		{
			name:   "literal comma in a branch name",
			args:   []string{"-i", "scratch\\,old", "--format", "plain"},
			output: "scratch,old\n",
		},
		{
			name:   "sorted JSON and active branch",
			args:   []string{"--include", "main,backup/v2/branch-0000", "--format", "json", "--color", "always"},
			output: "[{\"name\":\"backup/v2/branch-0000\",\"active\":true},{\"name\":\"main\",\"active\":false}]\n",
		},
		{
			name:   "empty JSON",
			args:   []string{"--include", "missing", "--format", "json"},
			output: "[]\n",
		},
		{
			name: "empty tree",
			args: []string{"--exclude", "[default],[other],backup"},
		},
		{
			name:   "custom formatting",
			args:   []string{"--config", filepath.Join(repo, "custom.toml"), "-i", "backup/v2/branch-0000,[default]", "--no-color"},
			output: "(default)\n  main\n\nbackup/\n  v2/\n    > branch-0000\n",
		},
		{
			name:   "sparse override",
			args:   []string{"--config", filepath.Join(repo, "custom.toml"), "-i", "backup/v2/branch-0000,[default]", "--sparse=false"},
			output: "(default)\n  main\nbackup/\n  v2/\n    > branch-0000\n",
		},
		{
			name:      "invalid format",
			args:      []string{"--format", "xml"},
			status:    2,
			errorText: "invalid --format value",
		},
		{
			name:      "unexpected argument",
			args:      []string{"typo"},
			status:    2,
			errorText: "unexpected argument",
		},
		{
			name:      "missing repository path",
			args:      []string{"--repo", filepath.Join(repo, "missing")},
			status:    1,
			errorText: "open repository",
		},
		{
			name:      "missing config",
			args:      []string{"--config", filepath.Join(repo, "missing.toml")},
			status:    1,
			errorText: "read config",
		},
		{
			name:   "version",
			args:   []string{"--version", "--config", filepath.Join(repo, "missing.toml")},
			output: "git-branch-grouper " + version + "\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var out, diagnostics bytes.Buffer
			status := run(append([]string{"--repo", repo, "--config", filepath.Join(repo, "default.toml")}, test.args...), &out, &diagnostics)
			if status != test.status || out.String() != test.output {
				t.Fatalf("status %d, stdout %q, stderr %q; want status %d, stdout %q", status, out.String(), diagnostics.String(), test.status, test.output)
			}
			if test.errorText == "" && diagnostics.Len() != 0 {
				t.Fatalf("unexpected stderr: %s", &diagnostics)
			}
			if test.errorText != "" && !strings.Contains(diagnostics.String(), test.errorText) {
				t.Fatalf("stderr %q does not contain %q", diagnostics.String(), test.errorText)
			}
		})
	}
}

func TestLargeBranchList(t *testing.T) {
	repo := branchFixture(t, 1000)
	var out, diagnostics bytes.Buffer
	status := run(append(stressArgs(repo), "--no-color"), &out, &diagnostics)
	if status != 0 {
		t.Fatalf("exit %d: %s", status, &diagnostics)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 746 || lines[0] != "backup/" || lines[1] != "    v2/" {
		t.Fatalf("expected 744 branches under a single subtree, got %d lines", len(lines))
	}
	for i, line := range lines[2:] {
		if want := fmt.Sprintf("        branch-%04d", i+256); line != want {
			t.Fatalf("line %d is %q, want %q", i+2, line, want)
		}
	}
}

func stressArgs(repo string) []string {
	excluded := make([]string, 256)
	for i := range excluded {
		excluded[i] = fmt.Sprintf("backup/v2/branch-%04d", i)
	}
	return []string{"--repo", repo, "--config", filepath.Join(repo, "default.toml"), "--include", "backup", "--exclude", strings.Join(excluded, ",")}
}

func branchFixture(t *testing.T, count int) string {
	t.Helper()
	root := t.TempDir()
	if _, err := gogit.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	const hash = "1111111111111111111111111111111111111111"
	var packed strings.Builder
	for _, name := range []string{"main", "scratch", "scratch,old"} {
		fmt.Fprintf(&packed, "%s refs/heads/%s\n", hash, name)
	}
	for i := range count {
		fmt.Fprintf(&packed, "%s refs/heads/backup/v2/branch-%04d\n", hash, i)
	}
	for name, content := range map[string]string{
		".git/packed-refs": packed.String(),
		".git/HEAD":        "ref: refs/heads/backup/v2/branch-0000\n",
		"default.toml":     "",
		"custom.toml":      "[main]\nsparse = true\n[format]\nindent = \"  \"\ngroup_prefix = \"({group})\"\nbranch_marker = \">\"\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestCLIColorModes(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	repo := branchFixture(t, 1)
	for _, test := range []struct {
		flags []string
		color bool
	}{
		{flags: nil},
		{flags: []string{"--color", "always"}, color: true},
		{flags: []string{"--color", "always", "--no-color"}},
		{flags: []string{"--color", "never"}},
	} {
		var out, diagnostics bytes.Buffer
		args := append([]string{"--repo", repo, "--config", filepath.Join(repo, "default.toml")}, test.flags...)
		if status := run(args, &out, &diagnostics); status != 0 {
			t.Fatalf("exit %d: %s", status, &diagnostics)
		}
		if colored := strings.Contains(out.String(), "\x1b["); colored != test.color {
			t.Errorf("%v: color = %v, want %v", test.flags, colored, test.color)
		}
	}
}

func TestCLIConfigDiscoveryAndDiagnostics(t *testing.T) {
	repo := branchFixture(t, 1)
	caller := t.TempDir()
	t.Chdir(caller)
	t.Setenv("XDG_CONFIG_HOME", caller)
	t.Setenv("HOME", caller)
	t.Setenv("USERPROFILE", caller)
	t.Setenv("APPDATA", caller)
	if err := os.WriteFile("config.toml", []byte("[unrelated"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, diagnostics bytes.Buffer
	args := []string{"--repo", repo, "--format", "json", "-i", "backup/", "--debug"}
	status := run(args, &out, &diagnostics)
	if status != 0 || out.String() != "[{\"name\":\"backup/v2/branch-0000\",\"active\":true}]\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
	if !strings.Contains(diagnostics.String(), "starting read branches") ||
		!strings.Contains(diagnostics.String(), "finished write output") {
		t.Fatalf("missing phase diagnostics: %q", &diagnostics)
	}
	if err := os.WriteFile("git-branch-grouper.toml", []byte("[malformed"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	diagnostics.Reset()
	if status := run(args, &out, &diagnostics); status != 1 || out.Len() != 0 || !strings.Contains(diagnostics.String(), "parse config") {
		t.Fatalf("expected a config error, got exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
	out.Reset()
	diagnostics.Reset()
	if status := run(append(args, "--no-config"), &out, &diagnostics); status != 0 {
		t.Fatalf("expected --no-config to bypass discovery, got exit %d: %s", status, &diagnostics)
	}
	if status := run([]string{"-i", "backup//missing"}, &out, &diagnostics); status != 2 {
		t.Fatalf("expected usage error for malformed selector, got exit %d", status)
	}
}
