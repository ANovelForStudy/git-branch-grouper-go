package git

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"

	"git-branch-grouper-plugin/internal/model"
)

type commitReader interface {
	Reference(plumbing.ReferenceName, bool) (*plumbing.Reference, error)
	CommitObject(plumbing.Hash) (*object.Commit, error)
}

func LoadCommitDates(repo Repository, branches []model.Branch, remote bool) error {
	if len(branches) == 0 {
		return nil
	}
	prefix := "refs/heads/"
	if remote {
		prefix = "refs/remotes/"
	}
	if native, ok := repo.(*reftableRepository); ok {
		return native.readCommitDates(branches, prefix)
	}
	reader, ok := repo.(commitReader)
	if !ok {
		return errors.New("repository does not support commit dates")
	}

	dates := make(map[plumbing.Hash]time.Time)
	for i := range branches {
		name := plumbing.ReferenceName(prefix + branches[i].Name)
		ref, err := reader.Reference(name, true)
		if errors.Is(err, plumbing.ErrReferenceNotFound) {
			continue
		}
		if err != nil {
			return fmt.Errorf("read ref %q: %w", name, err)
		}
		hash := ref.Hash()
		date, exists := dates[hash]
		if !exists {
			commit, err := reader.CommitObject(hash)
			if err != nil && !errors.Is(err, plumbing.ErrObjectNotFound) {
				return fmt.Errorf("read commit date for %q: %w", name, err)
			}
			if commit != nil {
				date = commit.Committer.When
			}
			dates[hash] = date
		}
		branches[i].Updated = date
	}
	return nil
}

func (r *reftableRepository) readCommitDates(branches []model.Branch, prefix string) error {
	out, err := r.run("for-each-ref", "--format=%(refname)%00%(committerdate:unix)", prefix)
	if err != nil {
		return err
	}
	dates := make(map[string]time.Time, len(branches))
	for line := range strings.SplitSeq(out, "\n") {
		if line == "" {
			continue
		}
		ref, stamp, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "\x00")
		name, hasPrefix := strings.CutPrefix(ref, prefix)
		if !ok || !hasPrefix {
			return errors.New("invalid ref and commit date returned by git for-each-ref")
		}
		if stamp != "" {
			unix, err := strconv.ParseInt(stamp, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid git commit date for ref %q: %w", ref, err)
			}
			dates[name] = time.Unix(unix, 0)
		}
	}
	for i := range branches {
		branches[i].Updated = dates[branches[i].Name]
	}
	return nil
}
