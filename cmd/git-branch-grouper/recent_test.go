package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	gogit "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

func TestCLIRecentBranchOrder(t *testing.T) {
	path := t.TempDir()
	repo, err := gogit.PlainInit(path, false)
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	for i, branch := range []string{"feat/a-old", "feat/z-new", "feat/y-tied"} {
		signature := &object.Signature{Name: "Fixture", Email: "test@example.invalid", When: time.Unix(int64(60+min(i, 1)), 0)}
		hash, err := worktree.Commit(branch, &gogit.CommitOptions{Author: signature, Committer: signature, AllowEmptyCommits: true})
		if err != nil {
			t.Fatal(err)
		}
		ref := plumbing.NewHashReference(plumbing.NewBranchReferenceName(branch), hash)
		if err := repo.Storer.SetReference(ref); err != nil {
			t.Fatal(err)
		}
	}
	missing := plumbing.NewHashReference(plumbing.NewBranchReferenceName("feat/b-unknown"), plumbing.NewHash("1111111111111111111111111111111111111111"))
	if err := repo.Storer.SetReference(missing); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"--format", "plain"}, "feat/a-old\nfeat/b-unknown\nfeat/y-tied\nfeat/z-new\n"},
		{[]string{"--format", "plain", "--sort", "recent"}, "feat/y-tied\nfeat/z-new\nfeat/a-old\nfeat/b-unknown\n"},
		{[]string{"--sort", "recent", "--no-color"}, "feat/\n    y-tied\n    z-new\n    a-old\n    b-unknown\n"},
	} {
		var out, diagnostics bytes.Buffer
		args := append([]string{"--repo", path, "--no-config", "-i", "feat"}, test.args...)
		if status := run(args, &out, &diagnostics); status != 0 || out.String() != test.want {
			t.Fatalf("%s: exit %d, stdout %q, want %q, stderr %q", strings.Join(test.args, " "), status, &out, test.want, &diagnostics)
		}
	}
}
