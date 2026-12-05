package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"git-branch-grouper-plugin/internal/config"
	"git-branch-grouper-plugin/internal/display"
	"git-branch-grouper-plugin/internal/filter"
	"git-branch-grouper-plugin/internal/git"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var include, exclude []string
	var repoPath, configPath, format, colorMode string
	var sparse, noColor, help, showVersion bool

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

	cfg, err := config.Load(configPath)
	if err != nil {
		return commandStatus(stderr, err)
	}
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "sparse" || f.Name == "s" {
			cfg.Main.Sparse = sparse
		}
	})

	repo, err := git.OpenRepo(repoPath)
	if err != nil {
		return commandStatus(stderr, err)
	}
	data, err := git.CollectBranches(repo)
	if err != nil {
		return commandStatus(stderr, err)
	}
	data = filter.Apply(data, include, exclude)

	if format != "tree" {
		return commandStatus(stderr, display.PrintList(stdout, data, format == "json"))
	}
	if noColor {
		colorMode = "never"
	}
	colored, restore := display.PrepareTerminal(stdout, colorMode)
	defer restore()
	return commandStatus(stderr, display.PrintTree(stdout, data, cfg, colored))
}

func commandStatus(stderr io.Writer, err error) int {
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

const usage = `git-branch-grouper — List and filter local Git branches.

Usage
  git-branch-grouper [flags]

Options
  -i, --include PATH   Include branches or subtrees (repeatable, comma-separated)
  -e, --exclude PATH   Exclude branches or subtrees after applying inclusions
      --repo PATH      Repository or a directory inside it (default .)
      --format FORMAT  tree, plain, or json (default tree)
  -s, --sparse         Separate tree groups with a blank line
      --color MODE     auto, always, or never (default auto)
  -n, --no-color       Disable colors
      --config PATH    Load configuration from a TOML file
  -v, --version        Print the program version
  -h, --help           Show this help

Examples
  git-branch-grouper -i feat -i "[default]" -e feat/legacy
  git-branch-grouper --repo ../project --format json
`
