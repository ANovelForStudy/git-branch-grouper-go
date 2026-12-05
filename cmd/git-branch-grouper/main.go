package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"git-branch-grouper-plugin/internal/config"
	"git-branch-grouper-plugin/internal/display"
	"git-branch-grouper-plugin/internal/filter"
	"git-branch-grouper-plugin/internal/git"
	"git-branch-grouper-plugin/internal/model"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var include, exclude []string
	var repoPath, configPath, profile, format, colorMode string
	var sortOrder string
	var sparse, noColor, noConfig, debug, remotes, help, showVersion bool

	flags := flag.NewFlagSet("git-branch-grouper", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	for _, name := range []string{"include", "i"} {
		flags.Func(name, "Include branches or paths (repeatable)", func(value string) error {
			include = append(include, filter.ParsePrefixList(value)...)
			return nil
		})
	}
	for _, name := range []string{"exclude", "e"} {
		flags.Func(name, "Exclude branches or paths (repeatable)", func(value string) error {
			exclude = append(exclude, filter.ParsePrefixList(value)...)
			return nil
		})
	}
	flags.BoolVar(&sparse, "sparse", false, "Separate tree groups with a blank line")
	flags.BoolVar(&sparse, "s", false, "Shorthand for --sparse")
	flags.BoolVar(&noColor, "no-color", false, "Disable colors")
	flags.BoolVar(&noColor, "n", false, "Shorthand for --no-color")
	flags.BoolVar(&help, "help", false, "Show help")
	flags.BoolVar(&help, "h", false, "Shorthand for --help")
	flags.BoolVar(&showVersion, "version", false, "Print version")
	flags.BoolVar(&showVersion, "v", false, "Shorthand for --version")
	flags.StringVar(&repoPath, "repo", ".", "Repository path")
	flags.StringVar(&configPath, "config", "", "Path to a TOML config file")
	flags.Func("profile", "Select a named configuration profile", func(name string) error {
		if name == "" {
			return fmt.Errorf("profile name cannot be empty")
		}
		profile = name
		return nil
	})
	flags.BoolVar(&noConfig, "no-config", false, "Use built-in defaults")
	flags.BoolVar(&remotes, "remotes", false, "List remote-tracking branches")
	flags.BoolVar(&debug, "debug", false, "Show processing phases on stderr")
	flags.Func("sort", "Sort by name or most recent commit date", func(order string) error {
		if order != "name" && order != "recent" {
			return fmt.Errorf("invalid --sort value %q", order)
		}
		sortOrder = order
		return nil
	})
	flags.StringVar(&format, "format", "tree", "Output format")
	flags.StringVar(&colorMode, "color", "auto", "Color policy")

	usageError := func(err error) int {
		fmt.Fprintf(stderr, "error: %v\nRun git-branch-grouper --help for usage.\n", err)
		return 2
	}
	if err := flags.Parse(args); err != nil {
		return usageError(err)
	}
	if flags.NArg() != 0 {
		return usageError(fmt.Errorf("unexpected argument %q", flags.Arg(0)))
	}
	if help {
		_, err := io.WriteString(stdout, usage)
		return commandStatus(stderr, err)
	}
	if showVersion {
		_, err := fmt.Fprintf(stdout, "git-branch-grouper %s\n", version)
		return commandStatus(stderr, err)
	}
	switch format {
	case "tree", "plain", "json":
	default:
		return usageError(fmt.Errorf("invalid --format value %q", format))
	}
	switch colorMode {
	case "auto", "always", "never":
	default:
		return usageError(fmt.Errorf("invalid --color value %q", colorMode))
	}

	if noConfig && configPath != "" {
		return usageError(fmt.Errorf("--no-config and --config cannot be combined"))
	}
	if noConfig && profile != "" {
		return usageError(fmt.Errorf("--no-config and --profile cannot be combined"))
	}
	for _, paths := range [][]string{include, exclude} {
		for _, path := range paths {
			if strings.HasPrefix(path, "/") || strings.Contains(path, "//") || strings.ContainsAny(path, "\\\r\n\t ") {
				return usageError(fmt.Errorf("invalid branch filter %q", path))
			}
		}
	}

	finished := debugPhase(stderr, debug, "load config")
	cfg := config.Default()
	if !noConfig {
		var err error
		if format == "tree" {
			cfg, err = config.Load(configPath, profile)
		} else {
			cfg, err = config.LoadSelection(configPath, profile)
		}
		if err != nil {
			return commandStatus(stderr, err)
		}
	}
	finished()
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "sparse" || f.Name == "s" {
			cfg.Main.Sparse = sparse
		}
	})

	finished = debugPhase(stderr, debug, "open repository")
	repo, err := git.OpenRepo(repoPath)
	if err != nil {
		return commandStatus(stderr, err)
	}
	finished()
	finished = debugPhase(stderr, debug, "read branches")
	data, err := git.CollectBranches(repo, remotes)
	if err != nil {
		return commandStatus(stderr, err)
	}
	finished()
	finished = debugPhase(stderr, debug, "group and filter branches")
	cfg.AssignGroups(data)
	data = filter.Apply(data, include, exclude)
	finished()
	recent := sortOrder == "recent"
	if recent {
		finished = debugPhase(stderr, debug, "read commit dates")
		if err := git.LoadCommitDates(repo, data, remotes); err != nil {
			return commandStatus(stderr, err)
		}
		finished()
	}
	finished = debugPhase(stderr, debug, "write output")
	defer finished()

	if format != "tree" {
		return commandStatus(stderr, display.PrintList(stdout, data, format == "json", recent))
	}
	if noColor {
		colorMode = "never"
	}
	colored, restore := display.PrepareTerminal(stdout, colorMode)
	defer restore()
	return commandStatus(stderr, display.PrintTree(stdout, model.BuildTree(data), cfg, colored, recent))
}

func debugPhase(stderr io.Writer, enabled bool, name string) func() {
	if !enabled {
		return func() {}
	}
	started := time.Now()
	fmt.Fprintf(stderr, "debug: starting %s\n", name)
	return func() {
		fmt.Fprintf(stderr, "debug: finished %s (%s)\n", name, time.Since(started).Round(time.Microsecond))
	}
}

func commandStatus(stderr io.Writer, err error) int {
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

const usage = `git-branch-grouper — List and filter Git branches.

Usage
  git-branch-grouper [flags]

Options
  -i, --include PATH   Include branches or subtrees (repeatable, comma-separated)
  -e, --exclude PATH   Exclude branches or subtrees after applying inclusions
      --repo PATH      Repository or a directory inside it (default .)
      --remotes        List remote-tracking branches
      --format FORMAT  tree, plain, or json (default tree)
      --sort ORDER     name or recent (default name)
  -s, --sparse         Separate tree groups with a blank line
      --color MODE     auto, always, or never (default auto)
  -n, --no-color       Disable colors
      --config PATH    Load configuration from a TOML file
      --profile NAME   Select a named configuration profile
      --no-config      Use built-in defaults
      --debug          Show processing phases on stderr
  -v, --version        Print the program version
  -h, --help           Show this help

Examples
  git-branch-grouper -i feat -i "[default]" -e feat/legacy
  git-branch-grouper --repo ../project --format json
`
