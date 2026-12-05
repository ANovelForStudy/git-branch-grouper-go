package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGroupRulesAreValidated(t *testing.T) {
	for _, test := range []struct {
		document string
		err      string
	}{
		{"[[group_rules]]\nid = \"default\"\nnames = [\"main\"]", "invalid group rule id"},
		{"[[group_rules]]\nid = \"release\"\nglobs = [\"release/[\"]", "invalid glob"},
		{"[[group_rules]]\nid = \"release\"\nprefixes = [\"/\"]", "invalid prefix"},
		{"[[group_rules]]\nid = \"release\"\nnames = [\"main\"]\ncolor = \"#q11\"", "invalid hex color"},
	} {
		file := filepath.Join(t.TempDir(), "grouping.toml")
		if err := os.WriteFile(file, []byte(test.document), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(file, ""); err == nil || !strings.Contains(err.Error(), test.err) {
			t.Fatalf("expected %q, got %v", test.err, err)
		}
	}
}
