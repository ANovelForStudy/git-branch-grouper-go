package git

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	gogit "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/storer"

	"git-branch-grouper-plugin/internal/model"
)

var defaultBranchNames = []string{"develop", "main", "master"}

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

func CollectBranches(repo Repository) (model.BranchData, error) {
	var activeName plumbing.ReferenceName
	head, err := repo.Head()
	switch {
	case err == nil:
		activeName = head.Name()
	case errors.Is(err, plumbing.ErrReferenceNotFound):
		// An unborn HEAD has no branch reference yet.
	default:
		return model.BranchData{}, fmt.Errorf("read HEAD: %w", err)
	}

	branches, err := repo.Branches()
	if err != nil {
		return model.BranchData{}, fmt.Errorf("list branches: %w", err)
	}

	data := model.BranchData{MainGroups: make(map[string]*model.Node)}
	err = branches.ForEach(func(branch *plumbing.Reference) error {
		refName := branch.Name()
		name := strings.TrimPrefix(string(refName), "refs/heads/")
		isActive := refName == activeName
		group, path, grouped := strings.Cut(name, "/")
		if !grouped {
			target := &data.OtherBranches
			if slices.Contains(defaultBranchNames, name) {
				target = &data.DefaultBranches
			}
			if isActive {
				name = "* " + name
			}
			*target = append(*target, name)
			return nil
		}

		node := data.MainGroups[group]
		if node == nil {
			node = model.NewNode(group)
			data.MainGroups[group] = node
		}
		for part := range strings.SplitSeq(path, "/") {
			child := node.Children[part]
			if child == nil {
				child = model.NewNode(part)
				node.Children[part] = child
				node.SubKeys = append(node.SubKeys, part)
			}
			node = child
		}
		node.IsBranch = true
		node.IsActive = isActive
		return nil
	})
	if err != nil {
		return model.BranchData{}, fmt.Errorf("read branches: %w", err)
	}
	return data, nil
}
