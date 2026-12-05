package git

import (
	"slices"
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
	data, err := CollectBranches(repo)
	if err != nil || len(data.MainGroups)+len(data.DefaultBranches)+len(data.OtherBranches) != 0 {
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

	data, err = CollectBranches(repo)
	if err != nil {
		t.Fatal(err)
	}
	group := data.MainGroups["feat"]
	if group == nil || group.Children["with\u00a0space"] == nil || !group.Children["with\u00a0space"].IsActive || group.Children["@"] == nil {
		t.Fatalf("expected exact branch names and active branch, got %+v", group)
	}
	if !slices.Equal(data.DefaultBranches, []string{"main"}) {
		t.Fatalf("expected main as an inactive default branch, got %v", data.DefaultBranches)
	}

	if err := repo.Storer.SetReference(plumbing.NewHashReference(plumbing.HEAD, hash)); err != nil {
		t.Fatal(err)
	}
	data, err = CollectBranches(repo)
	if err != nil {
		t.Fatal(err)
	}
	if data.MainGroups["feat"].Children["with\u00a0space"].IsActive {
		t.Fatal("detached HEAD should not mark a branch active")
	}
}
