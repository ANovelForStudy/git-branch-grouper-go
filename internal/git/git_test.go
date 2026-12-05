package git

import (
	"maps"
	"testing"

	gogit "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/storage/memory"
)

func TestCollectBranches_HEADStatesAndExactBranchNames(t *testing.T) {
	repo, err := gogit.Init(memory.NewStorage())
	if err != nil {
		t.Fatal(err)
	}
	data, err := CollectBranches(repo, false)
	if err != nil || len(data) != 0 {
		t.Fatalf("unborn HEAD: got %+v, err %v", data, err)
	}

	hash := plumbing.NewHash("1111111111111111111111111111111111111111")
	active := plumbing.NewBranchReferenceName("feat/with\u00a0space")
	at := plumbing.NewBranchReferenceName("feat/@")
	for _, ref := range []*plumbing.Reference{
		plumbing.NewHashReference(active, hash),
		plumbing.NewHashReference(at, hash),
		plumbing.NewHashReference(plumbing.Main, hash),
		plumbing.NewSymbolicReference(plumbing.HEAD, active),
	} {
		if err := repo.Storer.SetReference(ref); err != nil {
			t.Fatal(err)
		}
	}

	data, err = CollectBranches(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]bool)
	for _, branch := range data {
		got[branch.Name] = branch.Active
	}
	want := map[string]bool{"feat/with\u00a0space": true, "feat/@": false, "main": false}
	if !maps.Equal(got, want) {
		t.Fatalf("branches = %v, want %v", got, want)
	}

	if err := repo.Storer.SetReference(plumbing.NewHashReference(plumbing.HEAD, hash)); err != nil {
		t.Fatal(err)
	}
	data, err = CollectBranches(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, branch := range data {
		if branch.Active {
			t.Fatal("detached HEAD should not mark a branch active")
		}
	}
}
