package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/storer"
)

const nativeGitTimeout = 10 * time.Second

type reftableRepository struct {
	path       string
	executable string
}

func openReftableRepo(path string) (Repository, error) {
	executable, err := exec.LookPath("git")
	if err != nil {
		return nil, fmt.Errorf("open reftable repository: Git with reftable support is required: %w", err)
	}
	return &reftableRepository{path: path, executable: executable}, nil
}

func (r *reftableRepository) Head() (*plumbing.Reference, error) {
	hashText, err := r.run("rev-parse", "--verify", "--quiet", "HEAD")
	if exitCode(err) == 1 {
		return nil, plumbing.ErrReferenceNotFound
	}
	if err != nil {
		return nil, err
	}
	hash, ok := gitObjectID(strings.TrimSpace(hashText))
	if !ok {
		return nil, errors.New("invalid object ID for HEAD")
	}

	name, err := r.run("symbolic-ref", "--quiet", "HEAD")
	if exitCode(err) == 1 {
		return plumbing.NewHashReference(plumbing.HEAD, hash), nil
	}
	if err != nil {
		return nil, err
	}
	return plumbing.NewHashReference(plumbing.ReferenceName(strings.TrimRight(name, "\r\n")), hash), nil
}

func (r *reftableRepository) Branches() (storer.ReferenceIter, error) {
	return r.readReferences("refs/heads/")
}

func (r *reftableRepository) References() (storer.ReferenceIter, error) {
	return r.readReferences("refs/")
}

func (r *reftableRepository) readReferences(pattern string) (storer.ReferenceIter, error) {
	out, err := r.run("for-each-ref", "--format=%(refname)%00%(objectname)%00%(symref)", pattern)
	if err != nil {
		return nil, err
	}

	var refs []*plumbing.Reference
	for line := range strings.SplitSeq(out, "\n") {
		if line == "" {
			continue
		}
		fields := strings.SplitN(strings.TrimSuffix(line, "\r"), "\x00", 3)
		if len(fields) != 3 || !strings.HasPrefix(fields[0], pattern) {
			return nil, errors.New("invalid reference returned by git for-each-ref")
		}

		name := plumbing.ReferenceName(fields[0])
		if fields[2] != "" {
			refs = append(refs, plumbing.NewSymbolicReference(name, plumbing.ReferenceName(fields[2])))
			continue
		}
		hash, ok := gitObjectID(fields[1])
		if !ok {
			return nil, fmt.Errorf("invalid object ID for reference %q", name)
		}
		refs = append(refs, plumbing.NewHashReference(name, hash))
	}
	return storer.NewReferenceSliceIter(refs), nil
}

func gitObjectID(input string) (plumbing.Hash, bool) {
	if len(input) != 40 && len(input) != 64 {
		return plumbing.ZeroHash, false
	}
	return plumbing.FromHex(input)
}

func (r *reftableRepository) run(operation string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), nativeGitTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, r.executable, append([]string{"-C", r.path, "--no-optional-locks", operation}, args...)...)
	cmd.WaitDelay = time.Second
	cmd.Env = withoutRepositoryEnv(cmd.Environ())

	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("git %s: %w", operation, ctx.Err())
	}
	if err != nil {
		var failure *exec.ExitError
		if errors.As(err, &failure) && len(failure.Stderr) > 0 {
			return "", fmt.Errorf("git %s: %s: %w", operation, strings.TrimSpace(string(failure.Stderr)), err)
		}
		return "", fmt.Errorf("git %s: %w", operation, err)
	}
	return string(out), nil
}

func withoutRepositoryEnv(env []string) []string {
	clean := make([]string, 0, len(env))
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_CONFIG", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT",
			"GIT_OBJECT_DIRECTORY", "GIT_DIR", "GIT_WORK_TREE", "GIT_IMPLICIT_WORK_TREE", "GIT_GRAFT_FILE",
			"GIT_INDEX_FILE", "GIT_NO_REPLACE_OBJECTS", "GIT_REPLACE_REF_BASE", "GIT_NAMESPACE",
			"GIT_PREFIX", "GIT_SHALLOW_FILE", "GIT_COMMON_DIR":
			// A Git hook can supply these settings for a different repository.
		default:
			clean = append(clean, entry)
		}
	}
	return clean
}

func exitCode(err error) int {
	var failure *exec.ExitError
	if errors.As(err, &failure) {
		return failure.ExitCode()
	}
	return 0
}
