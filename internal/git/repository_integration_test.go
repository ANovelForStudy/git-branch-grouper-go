package git

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	gogit "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
)

func TestOpenRepoFilesystemFormats(t *testing.T) {
	gitPath := fixtureGit(t)
	for _, test := range []struct {
		name      string
		option    string
		useNative bool
	}{
		{name: "files", option: "--ref-format=files"},
		{name: "sha256", option: "--object-format=sha256"},
		{name: "reftable", option: "--ref-format=reftable", useNative: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := t.TempDir()
			initFixture(t, gitPath, path, test.option)
			assertBranchData(t, path, nil, "", false, test.useNative)

			runFixtureGit(t, gitPath, path, "commit", "--allow-empty", "-m", "initial")
			runFixtureGit(t, gitPath, path, "branch", "feature/login")
			if !test.useNative {
				runFixtureGit(t, gitPath, path, "pack-refs", "--all")
			}

			nested := filepath.Join(path, "nested")
			if err := os.Mkdir(nested, 0o755); err != nil {
				t.Fatal(err)
			}
			assertBranchData(t, nested, []string{"* main"}, "feature/login", false, test.useNative)

			runFixtureGit(t, gitPath, path, "switch", "--detach")
			assertBranchData(t, path, []string{"main"}, "feature/login", false, test.useNative)
		})
	}
}

func TestOpenRepoLinkedWorktreeAndBare(t *testing.T) {
	gitPath := fixtureGit(t)
	root := t.TempDir()
	path := filepath.Join(root, "regular")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	initFixture(t, gitPath, path, "")
	runFixtureGit(t, gitPath, path, "commit", "--allow-empty", "-m", "initial")
	runFixtureGit(t, gitPath, path, "pack-refs", "--all")

	linked := filepath.Join(root, "linked")
	runFixtureGit(t, gitPath, path, "worktree", "add", "-b", "feature/linked", linked)
	assertBranchData(t, linked, []string{"main"}, "feature/linked", true, false)
	assertBranchData(t, path, []string{"* main"}, "feature/linked", false, false)

	bare := filepath.Join(root, "bare")
	runFixtureGit(t, gitPath, path, "clone", "--bare", path, bare)
	assertBranchData(t, bare, []string{"* main"}, "feature/linked", false, false)
}

func TestReftableRefsKeepIDsAndSymbolicTargets(t *testing.T) {
	gitPath := fixtureGit(t)
	path := t.TempDir()
	initFixture(t, gitPath, path, "--ref-format=reftable")
	runFixtureGit(t, gitPath, path, "commit", "--allow-empty", "-m", "initial")
	wantHash := runFixtureGit(t, gitPath, path, "rev-parse", "HEAD")
	runFixtureGit(t, gitPath, path, "update-ref", "refs/remotes/origin/main", wantHash)
	runFixtureGit(t, gitPath, path, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")

	unrelated := t.TempDir()
	t.Setenv("GIT_DIR", unrelated)
	t.Setenv("GIT_COMMON_DIR", unrelated)
	t.Setenv("GIT_WORK_TREE", unrelated)
	t.Setenv("GIT_NAMESPACE", "unrelated")

	repo, err := OpenRepo(path)
	if err != nil {
		t.Fatal(err)
	}
	head, err := repo.Head()
	if err != nil || head.Name() != plumbing.Main || head.Hash().String() != wantHash {
		t.Fatalf("unexpected HEAD: %v, %v", head, err)
	}

	iter, err := repo.References()
	if err != nil {
		t.Fatal(err)
	}
	refs := make(map[plumbing.ReferenceName]*plumbing.Reference)
	if err := iter.ForEach(func(ref *plumbing.Reference) error {
		refs[ref.Name()] = ref
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	remoteBranch := plumbing.ReferenceName("refs/remotes/origin/main")
	remote := refs[remoteBranch]
	if remote == nil || remote.Hash().String() != wantHash {
		t.Fatalf("unexpected remote branch: %v", remote)
	}
	branches, err := CollectBranches(repo, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := LoadCommitDates(repo, branches, true); err != nil {
		t.Fatal(err)
	}
	if len(branches) != 1 || branches[0].Updated.IsZero() {
		t.Fatalf("expected commit date for the reftable remote, got %+v", branches)
	}

	remoteHead := refs["refs/remotes/origin/HEAD"]
	if remoteHead == nil || remoteHead.Type() != plumbing.SymbolicReference || remoteHead.Target() != remoteBranch {
		t.Fatalf("unexpected remote HEAD: %v", remoteHead)
	}
}

func TestOpenReftableRepoReportsMissingGit(t *testing.T) {
	gitPath := fixtureGit(t)
	path := t.TempDir()
	initFixture(t, gitPath, path, "--ref-format=reftable")
	t.Setenv("PATH", t.TempDir())
	repo, err := OpenRepo(path)
	if repo != nil || err == nil || !strings.Contains(err.Error(), "Git with reftable support is required") {
		t.Fatalf("expected a missing Git diagnostic, got repo=%v, err=%v", repo, err)
	}
}

func TestOpenRepoRejectsOtherUnknownExtensions(t *testing.T) {
	path := t.TempDir()
	if _, err := gogit.PlainInit(path, false); err != nil {
		t.Fatal(err)
	}
	content := "[core]\n\trepositoryformatversion = 1\n[extensions]\n\tnot-supported = true\n"
	if err := os.WriteFile(filepath.Join(path, ".git", "config"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	repo, err := OpenRepo(path)
	if repo != nil || !errors.Is(err, gogit.ErrUnknownExtension) {
		t.Fatalf("expected go-git unsupported extension error, got repo=%v, err=%v", repo, err)
	}
}

func assertBranchData(t *testing.T, path string, defaults []string, name string, active, wantNative bool) {
	t.Helper()
	repo, err := OpenRepo(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, native := repo.(*reftableRepository); native != wantNative {
		t.Fatalf("unexpected backend %T", repo)
	}

	data, err := CollectBranches(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	expected := make(map[string]bool)
	for _, entry := range defaults {
		branch, isActive := strings.CutPrefix(entry, "* ")
		expected[branch] = isActive
	}
	if name != "" {
		expected[name] = active
	}
	if len(data) != len(expected) {
		t.Fatalf("branches = %+v, want %v", data, expected)
	}
	for _, branch := range data {
		if want, ok := expected[branch.Name]; !ok || want != branch.Active {
			t.Fatalf("unexpected branch %+v, expected %v", branch, expected)
		}
		delete(expected, branch.Name)
	}
}

func fixtureGit(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("git")
	if err != nil {
		t.Skipf("Git is unavailable: %v", err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "empty-git-config"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("LC_ALL", "C")
	return path
}

func initFixture(t *testing.T, gitPath, path, option string) {
	t.Helper()
	args := []string{"init", "--initial-branch=main"}
	if option != "" {
		args = append(args, option)
	}
	out, err := fixtureCommand(t, gitPath, path, args...)
	if err != nil && (strings.Contains(out, "unknown option") || strings.Contains(out, "unknown ref storage format") || strings.Contains(out, "unknown hash algorithm")) {
		t.Skipf("Git does not support %s: %s", option, out)
	}
	if err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
}

func runFixtureGit(t *testing.T, gitPath, path string, args ...string) string {
	t.Helper()
	out, err := fixtureCommand(t, gitPath, path, args...)
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

func fixtureCommand(t *testing.T, gitPath, path string, args ...string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cfg := []string{"-C", path, "-c", "user.name=Branch Fixture", "-c", "user.email=fixture@example.invalid"}
	cmd := exec.CommandContext(ctx, gitPath, append(cfg, args...)...)
	cmd.Env = withoutRepositoryEnv(cmd.Environ())
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
