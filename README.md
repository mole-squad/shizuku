# shizuku

Shizuku is a Go library for managing dotfiles. It generates config files from templates, installs the tools behind them, and syncs everything to the right places. You compose your own binary: create a `shizuku.Builder`, register the apps you want, and supply your own data (themes, options, identities).

Apps come in three categories and are installed in this order, so later ones can build on earlier ones:

- `languages/`: toolchains (golang, rust, typescript, ...)
- `programs/`: regular programs (git, helix, lsd, ...)
- `agents/`: agentic coding tools (claude, opencode)

## Usage

```sh
go get github.com/mole-squad/shizuku
```

A minimal `main.go`:

```go
package main

import (
	"fmt"
	"os"

	shizuku "github.com/mole-squad/shizuku"
	"github.com/mole-squad/shizuku/programs/bat"
	"github.com/mole-squad/shizuku/programs/lsd"
)

func main() {
	b := shizuku.New(
		shizuku.WithPrograms(bat.New(), lsd.New()),
	)

	if err := b.Command().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

The same program is in [`examples/minimal`](examples/minimal). The resulting binary has these commands:

| Command | What it does |
|---|---|
| `sync` | Generate every app's files and write them to their destinations |
| `diff` | Show what the next `sync` would change |
| `install [app...]` | Install the apps' dependencies (all apps, or the named ones) |
| `upgrade [app...]` | Upgrade installed packages to their latest versions |
| `clean [app...]` | Delete caches that have grown too large |
| `list` | List the apps active in the current profile |
| `config get\|set` | Read or write `~/.config/shizuku/shizuku.yml` |

Use `-p NAME` (or `profile` in `shizuku.yml`, or `SHIZUKU_PROFILE`) to pick a profile.

## Profiles

Apps passed to `shizuku.New` form the base profile. `shizuku.WithProfile(name, ...)` adds a named profile on top of it, and `shizuku.Extends(other)` makes it build on another profile. An app in a profile replaces a base app with the same name.

```go
b := shizuku.New(
	shizuku.WithPrograms(bat.New(), lsd.New()),
	shizuku.WithProfile("desktop",
		shizuku.WithPrograms(git.New(git.Options{ /* ... */ })),
	),
)
```

## Releases

Every push to `main` runs `.github/workflows/release.yml`, which tags the next `vX.Y.Z` after the latest `v*` tag and creates a GitHub release with generated notes. The first release is `v0.1.0`. The bump comes from the head commit message (the squash-merge title or body):

- default: patch
- `#minor`: minor
- `#major`: major

A commit that is already tagged is skipped.

## Themes and styles

`shizuku.WithStyles(styles.New(styles.WithTheme(themes.Monade), ...))` sets the theme, window opacity and gaps that apps read when they render their templates. `styles/themes` holds the ready-made themes (`themes.All`).

## Writing apps

An app is a Go type with a `Name()` method plus any of the optional interfaces in the [`app`](app) package: `Installer`, `FileGenerator`, `FileSyncer`, `Cleaner`, `EnvProvider`, `AgentConfigProvider`. Apps from this repo and your own go through the same `shizuku.With*` options. See the [`app`](app) package for the interfaces and the existing apps under `languages/`, `programs/` and `agents/` for examples.
