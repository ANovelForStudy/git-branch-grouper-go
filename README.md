# 🌿🎨 Git Branch Grouper

A fast, colorized CLI tool that displays git branches grouped by prefix with hierarchical navigation and powerful filtering.

### Demo

![Demo](images/diff.jpg)

### Core Principles

* **Native Git Access**: Ordinary repositories use `go-git` directly. Repositories with `reftable` use a compatible installed Git.
* **Hierarchical Branch View**: Branches like `feat/auth/login` render as a navigable tree, not a flat list.
* **Powerful Filtering**: Include or exclude branches at any depth with slash-separated paths (`backup/v2/refactor`).
* **Color-Coded Output**: Every group gets its own color. Supports named ANSI colors, 256-color, and hex (`#RRGGBB`) via `config.toml`.


### Features

| Feature | Description |
|---|---|
| **Prefix Grouping** | Branches are automatically grouped by their first path segment (`feat/`, `fix/`, etc.) |
| **Hierarchical Tree** | Deep paths like `feat/auth/login` display as a nested tree structure |
| **Include Filter** | Show only specific groups or sub-paths (`-i feat,backup/v1`) |
| **Exclude Filter** | Hide specific groups or sub-paths (`-e old,backup/v2`) |
| **Active Branch Star** | The current branch is marked with a `*` prefix |
| **Sparse Mode** | Add blank lines between groups for visual separation (`-s`) |
| **Custom Colors** | Named ANSI, 256-color, and hex (`#RRGGBB`) per group via TOML |
| **No-Color Mode** | `--no-color` disables colors. `NO_COLOR` controls automatic color. |
| **Custom Config** | `--config` flag for explicit config file path (CI/CD, alternate configs) |
| **Default Branch Detection** | `main`, `master`, `develop` are automatically categorized |


### Download

Pre-built binaries are available for **Windows**, **Linux**, and **macOS** on the [Releases](https://github.com/ANovelForStudy/git-branch-grouper-go/releases) page.

| Platform | Architecture | Archive |
|---|---|---|
| Windows | x64 | `.zip` |
| Windows | ARM64 | `.zip` |
| Linux | x64 | `.tar.gz` |
| Linux | ARM64 | `.tar.gz` |
| macOS | Intel | `.tar.gz` |
| macOS | Apple Silicon | `.tar.gz` |

Download the archive for your system, extract the binary, and place it in your `PATH`:

```bash
# Linux / macOS
tar -xzf git-branch-grouper_*_linux_amd64.tar.gz
sudo mv git-branch-grouper /usr/local/bin/

# Windows (PowerShell)
Expand-Archive git-branch-grouper_*_windows_amd64.zip -DestinationPath .
Move-Item git-branch-grouper.exe C:\Windows\System32\
```


### Build from Source

Requires [Go 1.26.2+](https://go.dev/dl/) installed.

```bash
git clone https://github.com/ANovelForStudy/git-branch-grouper-go.git
cd git-branch-grouper-go
go build -o git-branch-grouper ./cmd/git-branch-grouper
./git-branch-grouper
```


### Usage

```
git-branch-grouper [flags]
```

#### Flags

| Flag | Short | Description |
|---|---|---|
| `--include` | `-i` | Include branch names or subtrees (repeatable, comma-separated) |
| `--exclude` | `-e` | Exclude branches or subtrees after inclusions (repeatable, comma-separated) |
| `--repo PATH` | | Repository or a directory inside it (default `.`) |
| `--remotes` | | List remote-tracking branches from local refs |
| `--format FORMAT` | | `tree` (default), `plain`, or `json` |
| `--sort ORDER` | | `name` (default) or `recent` |
| `--sparse` | `-s` | Separate tree groups with a blank line. Use `--sparse=false` to override sparse mode from config. |
| `--color MODE` | | `auto` (default), `always`, or `never` |
| `--no-color` | `-n` | Disable colored output |
| `--config` | | Path to config file |
| `--profile NAME` | | Select a named config profile |
| `--no-config` | | Use built-in defaults |
| `--debug` | | Report processing phases and durations on stderr |
| `--version` | `-v` | Print version and exit |
| `--help` | `-h` | Show help message |

#### Environment Variables

| Variable | Description |
|---|---|
| `NO_COLOR` | A non-empty value disables colors in `auto` mode |

#### Filtering

Filters are case-sensitive and match complete path segments. An inclusion such as
`-i feat/auth` selects that subtree. Use `-i main` for the exact branch name,
`-i "[default]"` for `main`, `master`, and `develop` together, or
`-i "[other]"` for all remaining branches without a slash. An unqualified name
can select both a branch with that exact name and a subtree rooted at that name.
A trailing slash is optional in subtree filters. Escape a literal comma in a branch name as `\,` in a quoted filter argument.

Multiple inclusions are combined, and exclusions are then applied to the result.
For example, `-i feat -i "[default]" -e feat/legacy -e master` keeps the selected
groups and removes the `feat/legacy` subtree and the `master` branch.
With exclusions alone, all branches are eligible.

#### Remote-tracking branches

Use `--remotes` to list locally stored remote-tracking branches such as
`origin/feat/login`. Combine it with `-i origin/feat` to narrow the list.
The command uses existing refs in the repository and skips symbolic remote
HEAD aliases. The default scope remains local branches.

#### Output formats

- `tree` shows nonempty groups and marks the active branch. Colors are automatic
  for terminal output. Use `--color always` to force ANSI in redirected tree output,
  or `--no-color` to disable colors regardless of the color mode.
- `plain` writes full branch names, one per line, in lexicographic order.
- `json` writes a sorted array of objects with `name` and `active` fields.

Use `--sort recent` for newest commit dates first. Tree sorting applies within each group, using the newest descendant for nested folders. Equal or unavailable dates fall back to the branch name, with unavailable dates listed last. The JSON fields stay the same.

Plain and JSON output load group rules and profiles while ignoring tree colors and formatting.

An empty result exits successfully. Tree and plain output are empty and JSON
returns `[]`. Results go to stdout and errors go to stderr. Exit status `2`
means invalid command-line arguments and `1` means an operational error.

#### Examples

Show only `feat` and `fix` groups:
```bash
git-branch-grouper --include feat,fix
```

Hide the `v2` subtree inside `backup`:
```bash
git-branch-grouper -e backup/v2
```

Show `feat` group and only `v1` inside `backup`:
```bash
git-branch-grouper -i backup/v1,feat
```

Display with blank lines between groups:
```bash
git-branch-grouper -s
```

Read branch names from another repository in a script:

```bash
git-branch-grouper --repo ../another-project --format json
```

Use a custom config file:
```bash
git-branch-grouper --config /path/to/config.toml
```

Disable colors:
```bash
git-branch-grouper --no-color
# or
NO_COLOR=1 git-branch-grouper
```


### Branch Groups

| Group | Description |
|---|---|
| `[default]` | Standard branches: `main`, `master`, `develop` |
| `[other]` | Branches without a recognized group prefix (hidden when empty) |
| `prefix/` | Hierarchical groups (`feat/`, `fix/`, `hotfix/`, etc.) |
| `sub/path` | Nested sub-paths within groups (`backup/v2`, `feat/auth/login`) |


### Configuration

Config is loaded from the first path found, or explicitly via `--config`:

1. `./git-branch-grouper.toml` (current directory)
2. `$XDG_CONFIG_HOME/git-branch-grouper/config.toml`
3. The OS user configuration directory, then `~/.config/git-branch-grouper/config.toml`
4. `<binary-dir>/git-branch-grouper.toml`

Rename a legacy working-directory `config.toml` to `git-branch-grouper.toml` for automatic discovery, or pass `--config config.toml`. Use `--no-config` to bypass discovery. An unreadable explicit path or invalid TOML produces an error.

#### Profiles

Set `default_profile` before the first TOML table to select a profile automatically.
Use `--profile compact` to select it for one invocation. Profiles inherit top-level
settings, merge color tables by key, and can override values with `false` or an
empty string. Command-line overrides such as `--sparse=false` take precedence.
An unknown profile name returns an error.

```toml
default_profile = "compact"

[format]
branch_marker = "*"

[profiles.compact.main]
sparse = false

[profiles.compact.format]
indent = "  "

[profiles.compact.groups]
feat = "#4ADE80"
```

#### Config File Reference

```toml
[main]
sparse = false

[format]
group_prefix = "[{group}]"
indent       = "  "
branch_marker = "*"

[colors]
default     = "#FF3333"
other       = "#FBBF24"
active_star = "#b7ff32"

[groups]
# STABLE
backup   = "#64748B"
default  = "#1E293B"

# DEVELOPMENT
feat     = "#10B981"
refactor = "#34D399"

# CRITICAL
fix      = "#EF4444"
hotfix   = "#DC2626"

# INFRASTRUCTURE
build    = "#3B82F6"
ci       = "#22D3EE"
release  = "#0EA5E9"

# DOCUMENTATION & TESTS
docs     = "#818CF8"
test     = "#C084FC"

# UTILITY
chore    = "#9CA3AF"

# LEGACY & EXPERIMENTS
old      = "#F59E0B"
exp      = "#F97316"
```

#### Tree appearance

In `[format]`, use `group_title = "{group}/"` for named groups and
`group_prefix = "[{group}]"` for the default and other groups. Use
`hide_group_headers = true` for a tree without headers. Set `max_depth`
from 1 to 64 to control where deep paths are compacted. The default, also
selected by 0, is 16. Indent strings can contain up to 32 characters.
Use `branch_marker = ""` to hide the active marker.

#### Custom branch groups

Use `[branches]` to change the names in `[default]` and the order of tree
groups. Group IDs in `group_order` appear first, in the listed order. Remaining
groups use the standard order. Select a group in any output mode with a
bracketed selector such as `-i "[review]"`.

```toml
[branches]
default = ["main", "integration"]
group_order = ["[default]", "review", "releases", "[other]"]

[[group_rules]]
id = "review"
label = "Ready for review"
color = "#60A5FA"
names = ["staging"]
prefixes = ["feat/review/"]

[[group_rules]]
id = "releases"
globs = ["release/*"]
```

The first matching rule wins. Names match exactly, prefixes match complete
path segments, and globs use slash-separated path matching. The rule color
overrides `[groups]` for its group. A rule without a label uses its ID.
The active profile can override `[branches]` and the entire rule list.

#### Color Formats

Colors accept named ANSI, palette indexes, and hex RGB. Use `none` to disable styling for a single element. Invalid values produce a config error.

| Format | Example | Description |
|---|---|---|
| Named ANSI | `red`, `hi-green`, `cyan` | 16 standard terminal colors |
| 256-color | `196`, `226` | ANSI 256-color palette (0-255) |
| Hex RGB | `#FF3333`, `#f00` | TrueColor hex (6-digit or 3-digit shorthand) |

Named ANSI colors: `black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white` and their `hi-` variants.


### Project Structure

```
.
├── cmd/
│   └── git-branch-grouper/
│       └── main.go                  # Entry point, CLI flags, usage text
├── internal/
│   ├── config/
│   │   ├── config.go                # Config loading and TOML parsing
│   │   └── config_test.go           # Config unit tests
│   ├── model/
│   │   └── model.go                 # Domain types: Node, BranchData
│   ├── git/
│   │   └── git.go                   # Repository operations, branch collection
│   ├── filter/
│   │   ├── filter.go                # Branch filtering and tree manipulation
│   │   └── filter_test.go           # Filter unit tests
│   └── display/
│       ├── display.go               # Terminal output and color rendering
│       ├── list.go                  # Plain and JSON output
│       └── display_test.go          # Display unit tests
├── git-branch-grouper.toml                      # Default color and group configuration
├── justfile                         # Development recipes (build, test, lint, release)
├── go.mod
└── go.sum
```


### Development

The project uses [just](https://github.com/casey/just) as a task runner.

```bash
just --list              # Show all available recipes
```

#### Git hooks

Run `git config --local core.hooksPath .githooks` once from the clone.
The pre-commit hook checks whitespace and formatting in the staged Go files.
The pre-push hook checks formatting and module files, then runs vet and tests.
The hooks use the Git shell and Go and leave files untouched.

#### Common Recipes

| Recipe | Description |
|---|---|
| `just build` | Build binary for current OS |
| `just run` | Build and run |
| `just test` | Run all tests |
| `just check` | Run format, vet, lint, and test |
| `just fmt` | Format with gofumpt |
| `just lint` | Run golangci-lint |
| `just patch` | Bump patch version, create tag |
| `just minor` | Bump minor version, create tag |
| `just major` | Bump major version, create tag |
| `just push-tags` | Push all tags to remote |
| `just release-snapshot` | GoReleaser snapshot (local) |
| `just tidy` | Update Go module dependencies |


### How It Works

1. Finds the Git repository starting at the working directory or the path passed to --repo
2. Collects all branches and builds a hierarchical tree based on `/` separators
3. Applies include/exclude filters if specified via flags
4. Renders the branch tree, a plain list, or JSON according to the selected format



### Running Tests

```bash
go test ./...
```


Pull requests run the test suite, static checks, and a build on Windows, Linux,
and macOS. The Windows suite also runs the CLI inside a pseudo console with a
timeout. Its fixture covers 1,000 packed branches and 256 overlapping exclusions.

### Dependencies

| Package | Purpose |
|---|---|
| [`go-git`](https://github.com/go-git/go-git) | Native Go git implementation |
| [`fatih/color`](https://github.com/fatih/color) | Terminal color output (ANSI, 256-color, TrueColor) |
| [`go-toml`](https://github.com/pelletier/go-toml) | TOML config file parsing |
