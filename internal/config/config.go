package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

const appName = "git-branch-grouper"
const projectConfig = appName + ".toml"

type Main struct {
	Sparse bool `toml:"sparse"`
}

type Format struct {
	GroupPrefix      string `toml:"group_prefix"`
	Indent           string `toml:"indent"`
	BranchMarker     string `toml:"branch_marker"`
	GroupTitle       string `toml:"group_title"`
	HideGroupHeaders bool   `toml:"hide_group_headers"`
	MaxDepth         int    `toml:"max_depth"`
}

type Config struct {
	Main       Main              `toml:"main"`
	Colors     map[string]string `toml:"colors"`
	Groups     map[string]string `toml:"groups"`
	Format     Format            `toml:"format"`
	Branches   BranchGrouping    `toml:"branches"`
	GroupRules []GroupRule       `toml:"group_rules"`
}

type configFile struct {
	Config
	DefaultProfile string                    `toml:"default_profile"`
	Profiles       map[string]map[string]any `toml:"profiles"`
}

func Default() Config {
	return Config{
		Colors: map[string]string{
			"default":     "#FF3333",
			"other":       "#FBBF24",
			"active_star": "#b7ff32",
		},
		Groups: map[string]string{
			"backup":   "#64748B",
			"default":  "#1E293B",
			"feat":     "#10B981",
			"refactor": "#34D399",
			"fix":      "#EF4444",
			"hotfix":   "#DC2626",
			"build":    "#3B82F6",
			"ci":       "#22D3EE",
			"release":  "#0EA5E9",
			"docs":     "#818CF8",
			"test":     "#C084FC",
			"chore":    "#9CA3AF",
			"old":      "#F59E0B",
			"exp":      "#F97316",
		},
		Branches: BranchGrouping{Default: []string{"develop", "main", "master"}},
		Format: Format{
			GroupPrefix:  "[{group}]",
			Indent:       "    ",
			BranchMarker: "*",
		},
	}

}

func Load(explicitPath, profile string) (Config, error) {
	path := explicitPath
	if path == "" {
		path = resolveConfigPath()
	}

	file, err := os.ReadFile(path)
	if err != nil {
		if explicitPath == "" && os.IsNotExist(err) {
			if profile != "" {
				return Config{}, fmt.Errorf("profile %q requires a configuration file", profile)
			}
			return Default(), nil
		}
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	document := configFile{Config: Default()}
	if err := toml.Unmarshal(file, &document); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}
	if profile == "" {
		profile = document.DefaultProfile
	}
	if profile != "" {
		values, found := document.Profiles[profile]
		if !found {
			return Config{}, fmt.Errorf("profile %q not found in config %q", profile, path)
		}
		// Apply only the selected overrides to the populated base configuration.
		overlay, err := toml.Marshal(values)
		if err == nil {
			err = toml.Unmarshal(overlay, &document.Config)
		}
		if err != nil {
			return Config{}, fmt.Errorf("apply profile %q in config %q: %w", profile, path, err)
		}
	}
	if err := document.Config.validateGrouping(); err != nil {
		return Config{}, fmt.Errorf("config %q: %w", path, err)
	}
	if err := document.Config.validateAppearance(); err != nil {
		return Config{}, fmt.Errorf("config %q: %w", path, err)
	}
	return document.Config, nil
}

func resolveConfigPath() string {
	if p := filepath.Join(".", projectConfig); fileExists(p) {
		return p
	}

	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		if p := filepath.Join(xdg, appName, "config.toml"); fileExists(p) {
			return p
		}
	}

	if dir, err := os.UserConfigDir(); err == nil {
		if p := filepath.Join(dir, appName, "config.toml"); fileExists(p) {
			return p
		}
	}

	if home, err := os.UserHomeDir(); err == nil {
		if p := filepath.Join(home, ".config", appName, "config.toml"); fileExists(p) {
			return p
		}
	}

	if execPath, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(execPath), projectConfig)
	}

	return filepath.Join(".", projectConfig)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
