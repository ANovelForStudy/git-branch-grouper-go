package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestDefaultFormatValues(t *testing.T) {
	cfg := Config{
		Colors: map[string]string{},
		Groups: map[string]string{},
		Format: Format{
			GroupPrefix:  "[{group}]",
			Indent:       "    ",
			BranchMarker: "*",
		},
	}

	if cfg.Format.GroupPrefix != "[{group}]" {
		t.Errorf("GroupPrefix = %q, want %q", cfg.Format.GroupPrefix, "[{group}]")
	}
	if cfg.Format.Indent != "    " {
		t.Errorf("Indent = %q, want %q", cfg.Format.Indent, "    ")
	}
	if cfg.Format.BranchMarker != "*" {
		t.Errorf("BranchMarker = %q, want %q", cfg.Format.BranchMarker, "*")
	}
}

func TestTOMLParseFullFormat(t *testing.T) {
	input := []byte(`
[format]
group_prefix = "({group})"
indent = "\t"
branch_marker = ">"
`)
	var cfg Config
	if err := toml.Unmarshal(input, &cfg); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if cfg.Format.GroupPrefix != "({group})" {
		t.Errorf("GroupPrefix = %q, want %q", cfg.Format.GroupPrefix, "({group})")
	}
	if cfg.Format.Indent != "\t" {
		t.Errorf("Indent = %q, want %q", cfg.Format.Indent, "\t")
	}
	if cfg.Format.BranchMarker != ">" {
		t.Errorf("BranchMarker = %q, want %q", cfg.Format.BranchMarker, ">")
	}
}

func TestTOMLParsePartialFormat(t *testing.T) {
	input := []byte(`
[format]
branch_marker = "+"
`)
	var cfg Config
	if err := toml.Unmarshal(input, &cfg); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if cfg.Format.BranchMarker != "+" {
		t.Errorf("BranchMarker = %q, want %q", cfg.Format.BranchMarker, "+")
	}
	if cfg.Format.GroupPrefix != "" {
		t.Errorf("GroupPrefix should be empty (zero value), got %q", cfg.Format.GroupPrefix)
	}
	if cfg.Format.Indent != "" {
		t.Errorf("Indent should be empty (zero value), got %q", cfg.Format.Indent)
	}
}

func TestTOMLParseEmptyFormat(t *testing.T) {
	input := []byte(`
[main]
sparse = true
`)
	var cfg Config
	if err := toml.Unmarshal(input, &cfg); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if cfg.Format.GroupPrefix != "" {
		t.Errorf("GroupPrefix should be empty, got %q", cfg.Format.GroupPrefix)
	}
	if cfg.Format.Indent != "" {
		t.Errorf("Indent should be empty, got %q", cfg.Format.Indent)
	}
	if cfg.Format.BranchMarker != "" {
		t.Errorf("BranchMarker should be empty, got %q", cfg.Format.BranchMarker)
	}
}

func TestLoadMergesDefaultsWithFile(t *testing.T) {
	cfg := Config{
		Colors: map[string]string{},
		Groups: map[string]string{},
		Format: Format{
			GroupPrefix:  "[{group}]",
			Indent:       "    ",
			BranchMarker: "*",
		},
	}

	input := []byte(`
[format]
branch_marker = "•"
`)
	if err := toml.Unmarshal(input, &cfg); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if cfg.Format.BranchMarker != "•" {
		t.Errorf("BranchMarker = %q, want %q", cfg.Format.BranchMarker, "•")
	}
	if cfg.Format.GroupPrefix != "[{group}]" {
		t.Errorf("GroupPrefix should retain default %q, got %q", "[{group}]", cfg.Format.GroupPrefix)
	}
	if cfg.Format.Indent != "    " {
		t.Errorf("Indent should retain default %q, got %q", "    ", cfg.Format.Indent)
	}
}

func TestLoadWithExplicitPath(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "custom.toml")
	content := []byte(`
[format]
branch_marker = "+"
`)
	if err := os.WriteFile(cfgPath, content, 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Format.BranchMarker != "+" {
		t.Errorf("BranchMarker = %q, want %q", cfg.Format.BranchMarker, "+")
	}
}

func TestLoadWithExplicitPathNotFound(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.toml"), ""); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected a missing config error, got %v", err)
	}
}

func TestLoadRejectsMalformedConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.toml")
	if err := os.WriteFile(path, []byte("[format"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path, ""); err == nil {
		t.Fatal("expected a parse error")
	}
}

func TestLoadProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profiles.toml")
	input := []byte(`
default_profile = "compact"

[main]
sparse = true

[format]
group_prefix = "({group})"
indent = "   "

[colors]
default = "yellow"
other = "cyan"

[groups]
feat = "#123"
old = "red"

[profiles.compact.main]
sparse = false

[profiles.compact.format]
indent = ""
branch_marker = ""

[profiles.compact.colors]
other = "magenta"

[profiles.compact.groups]
feat = "green"

[profiles.decorated.format]
branch_marker = ">"
`)
	if err := os.WriteFile(path, input, 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Main.Sparse || cfg.Format.Indent != "" || cfg.Format.BranchMarker != "" || cfg.Format.GroupPrefix != "({group})" {
		t.Errorf("default profile should apply explicit false and empty overrides: %+v, %+v", cfg.Main, cfg.Format)
	}
	if cfg.Colors["default"] != "yellow" || cfg.Colors["other"] != "magenta" || cfg.Colors["active_star"] == "" {
		t.Errorf("profile colors should merge into base and built-in colors: %v", cfg.Colors)
	}
	if cfg.Groups["feat"] != "green" || cfg.Groups["old"] != "red" || cfg.Groups["ci"] == "" {
		t.Errorf("profile group colors should merge into base and built-in colors: %v", cfg.Groups)
	}

	cfg, err = Load(path, "decorated")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Main.Sparse || cfg.Format.Indent != "   " || cfg.Format.BranchMarker != ">" {
		t.Errorf("explicit profile should inherit the base rather than the default profile: %+v, %+v", cfg.Main, cfg.Format)
	}
	if cfg.Groups["feat"] != "#123" || cfg.Colors["other"] != "cyan" {
		t.Errorf("explicit profile should inherit base colors: %v, %v", cfg.Colors, cfg.Groups)
	}
}

func TestLoadUnknownProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profiles.toml")
	if err := os.WriteFile(path, []byte("default_profile = \"missing\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path, ""); err == nil || !strings.Contains(err.Error(), "profile \"missing\" not found") {
		t.Errorf("expected a deterministic missing-profile error, got %v", err)
	}
}
