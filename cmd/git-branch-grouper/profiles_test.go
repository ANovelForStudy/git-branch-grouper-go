package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLISelectsNamedProfile(t *testing.T) {
	repo := branchFixture(t, 3)
	path := filepath.Join(t.TempDir(), "profiles.toml")
	content := []byte(
		"default_profile = \"default\"\n" +
			"[profiles.default.format]\nbranch_marker = \">\"\n" +
			"[profiles.compact.format]\nbranch_marker = \"\"\n",
	)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		flags  []string
		status int
		want   string
	}{
		{"default", nil, 0, "> branch-0000"},
		{"explicit", []string{"--profile", "compact"}, 0, "\n        branch-0000"},
		{"missing", []string{"--profile", "unknown"}, 1, "profile \"unknown\" not found"},
		{"empty", []string{"--profile="}, 2, "profile name cannot be empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := []string{"--repo", repo, "--config", path}
			if status := run(append(args, tc.flags...), &stdout, &stderr); status != tc.status {
				t.Fatalf("status = %d, want %d; stderr: %s", status, tc.status, &stderr)
			}
			got := stdout.String()
			if tc.status != 0 {
				got = stderr.String()
			}
			if !strings.Contains(got, tc.want) {
				t.Errorf("output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCLINoConfigRejectsProfile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	status := run([]string{"--no-config", "--profile", "compact"}, &stdout, &stderr)
	if status != 2 || !strings.Contains(stderr.String(), "--no-config and --profile cannot be combined") {
		t.Fatalf("expected a profile conflict, got status %d and %q", status, stderr.String())
	}
}
