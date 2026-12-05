package git

import (
	"errors"
	"fmt"
	"os"
	"strings"

	gogit "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/storer"

	"git-branch-grouper-plugin/internal/model"
)

type Repository interface {
	Head() (*plumbing.Reference, error)
	Branches() (storer.ReferenceIter, error)
	References() (storer.ReferenceIter, error)
}

func OpenRepo(path string) (Repository, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("open repository: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("open repository: %q is not a directory", path)
	}
	// Direct opening recognizes a bare repository before looking for a parent worktree.
	repo, err := gogit.PlainOpen(path)
	if errors.Is(err, gogit.ErrRepositoryNotExists) {
		repo, err = gogit.PlainOpenWithOptions(path, &gogit.PlainOpenOptions{DetectDotGit: true})
	}
	// go-git exposes the unsupported extension name only in the error text.
	if errors.Is(err, gogit.ErrUnknownExtension) && err.Error() == gogit.ErrUnknownExtension.Error()+": refstorage" {
		return openReftableRepo(path)
	}
	if err != nil {
		return nil, fmt.Errorf("open repository: %w", err)
	}
	return repo, nil
}

func CollectBranches(repo Repository, remote bool) ([]model.Branch, error) {
	var activeName plumbing.ReferenceName
	var refs storer.ReferenceIter
	var err error
	prefix := "refs/heads/"
	if remote {
		prefix = "refs/remotes/"
		refs, err = repo.References()
	} else {
		head, headErr := repo.Head()
		switch {
		case headErr == nil:
			activeName = head.Name()
		case errors.Is(headErr, plumbing.ErrReferenceNotFound):
			// An unborn HEAD has no branch reference yet.
		default:
			return nil, fmt.Errorf("read HEAD: %w", headErr)
		}
		refs, err = repo.Branches()
	}
	if err != nil {
		return nil, fmt.Errorf("list branches: %w", err)
	}

	var branches []model.Branch
	err = refs.ForEach(func(ref *plumbing.Reference) error {
		refName := ref.Name()
		name, match := strings.CutPrefix(string(refName), prefix)
		if !match || (remote && ref.Type() == plumbing.SymbolicReference) {
			return nil
		}
		branches = append(branches, model.Branch{
			Name: name, Active: refName == activeName, Group: model.GroupFor(name),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read branches: %w", err)
	}
	return branches, nil
}
