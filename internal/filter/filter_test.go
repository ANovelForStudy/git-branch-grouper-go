package filter

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"git-branch-grouper-plugin/internal/model"
)

func TestParsePrefixList(t *testing.T) {
	for input, want := range map[string][]string{
		"":                      nil,
		" feat/ , fix ,,":       {"feat", "fix"},
		`legacy\,keep,fix/bug/`: {"legacy,keep", "fix/bug"},
		"/, feat//":             {"/", "feat//"},
	} {
		if got := ParsePrefixList(input); !slices.Equal(got, want) {
			t.Errorf("ParsePrefixList(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestApply(t *testing.T) {
	branches := branchRecords("main", "scratch", "feature/auth/login", "feature/auth/logout", "feature/ui", "feature-old", "fix/bug")
	branches[2].Active = true
	for _, test := range []struct {
		name                   string
		include, exclude, want []string
	}{
		{name: "unfiltered", want: branchNames(branches)},
		{name: "combined", include: []string{"feature", "[default]"}, exclude: []string{"feature/auth/logout"}, want: []string{"main", "feature/auth/login", "feature/ui"}},
		{name: "parent after children", include: []string{"feature/auth/login", "feature"}, want: []string{"feature/auth/login", "feature/auth/logout", "feature/ui"}},
		{name: "parent before children", include: []string{"feature", "feature/auth/login"}, want: []string{"feature/auth/login", "feature/auth/logout", "feature/ui"}},
		{name: "exclude wins", include: []string{"feature/auth"}, exclude: []string{"feature"}, want: nil},
		{name: "overlap excluded once", exclude: []string{"feature/auth/logout", "feature/auth/login", "feature/auth/logout"}, want: []string{"main", "scratch", "feature/ui", "feature-old", "fix/bug"}},
		{name: "missing include", include: []string{"feature/auth/missing"}},
		{name: "group and flat branch", include: []string{"[feature]", "scratch"}, want: []string{"scratch", "feature/auth/login", "feature/auth/logout", "feature/ui"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			output := Apply(branches, test.include, test.exclude)
			if got := branchNames(output); !slices.Equal(got, test.want) {
				t.Fatalf("got %q, want %q", got, test.want)
			}
			for _, branch := range output {
				if branch.Active != (branch.Name == "feature/auth/login") {
					t.Fatalf("wrong active flag for %q", branch.Name)
				}
			}
		})
	}
}

func FuzzApply(f *testing.F) {
	for _, seed := range [][2]string{{"feat/", "feat/auth"}, {"main,[other]", "misc"}, {"[feat]", "feat/missing"}, {"", ""}} {
		f.Add(seed[0], seed[1])
	}
	branches := branchRecords("main", "misc", "feat/auth", "feat/auth/login", "feat/ui", "feat-old", "backup/dev")
	f.Fuzz(func(t *testing.T, rawInclude, rawExclude string) {
		in, out := ParsePrefixList(rawInclude), ParsePrefixList(rawExclude)
		slowMatch := func(branch model.Branch, selector string) bool {
			group := branch.Group
			if group != model.DefaultGroup && group != model.OtherGroup {
				group = "[" + group + "]"
			}
			return selector == branch.Name || selector == group || strings.HasPrefix(branch.Name, selector+"/")
		}
		var expected []string
		for _, branch := range branches {
			included := len(in) == 0 || slices.ContainsFunc(in, func(s string) bool { return slowMatch(branch, s) })
			excluded := slices.ContainsFunc(out, func(s string) bool { return slowMatch(branch, s) })
			if included && !excluded {
				expected = append(expected, branch.Name)
			}
		}
		if got := branchNames(Apply(branches, in, out)); !slices.Equal(got, expected) {
			t.Fatalf("got %q, want %q for include=%q exclude=%q", got, expected, rawInclude, rawExclude)
		}
	})
}

func BenchmarkApply(b *testing.B) {
	for _, count := range []int{1000, 10000} {
		branches := make([]model.Branch, count)
		for i := range branches {
			branches[i] = model.Branch{Name: fmt.Sprintf("feat/team-%02d/branch-%05d", i%10, i), Group: "feat"}
		}
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			b.ReportAllocs()
			include, exclude := []string{"feat"}, []string{"feat/team-01", "feat/team-02"}
			for b.Loop() {
				Apply(branches, include, exclude)
			}
		})
	}
}

func branchRecords(names ...string) []model.Branch {
	branches := make([]model.Branch, 0, len(names))
	for _, name := range names {
		branches = append(branches, model.Branch{Name: name, Group: model.GroupFor(name, []string{"main", "master", "develop"})})
	}
	return branches
}

func branchNames(branches []model.Branch) []string {
	var names []string
	for _, branch := range branches {
		names = append(names, branch.Name)
	}
	return names
}
