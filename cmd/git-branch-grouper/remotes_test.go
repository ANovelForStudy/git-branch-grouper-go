package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCLIRemoteTrackingBranches(t *testing.T) {
	repo := branchFixture(t, 1)
	file := filepath.Join(repo, ".git", "packed-refs")
	old, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	const remote = "1111111111111111111111111111111111111111 refs/remotes/origin/feat/login\n"
	if err := os.WriteFile(file, append(old, remote...), 0o644); err != nil {
		t.Fatal(err)
	}
	head := filepath.Join(repo, ".git", "refs", "remotes", "origin", "HEAD")
	if err := os.MkdirAll(filepath.Dir(head), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(head, []byte("ref: refs/remotes/origin/feat/login\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	args := []string{"--repo", repo, "--no-config", "--format", "json", "-i", "origin"}
	var out, diagnostics bytes.Buffer
	if status := run(args, &out, &diagnostics); status != 0 || out.String() != "[]\n" {
		t.Fatalf("local scope: exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
	out.Reset()
	if status := run(append(args, "--remotes"), &out, &diagnostics); status != 0 ||
		out.String() != "[{\"name\":\"origin/feat/login\",\"active\":false}]\n" {
		t.Fatalf("remote scope: exit %d, stdout %q, stderr %q", status, &out, &diagnostics)
	}
}
