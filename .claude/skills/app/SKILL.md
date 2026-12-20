---
name: app
description: Create, modify, and manage shizuku app configurations. Use when the user wants to create a new app, add template files to an app, or modify existing app structure.
---

# Shizuku App Manager

This skill helps create and manage shizuku apps in this library.

## What This Skill Does

1. **Scaffold new apps**: directory structure and Go type
2. **Add template files**: `.tmpl` files and assets in an app's `contents/`
3. **Modify existing apps**: change options, templates and installers
4. **Add installer logic**: an `Install()` method using `pkg.Install`

## App Structure Overview

Apps live in one of three category directories at the repo root:
- `languages/`: language toolchains (e.g. `golang`, `rust`)
- `programs/`: regular programs (e.g. `helix`, `git`)
- `agents/`: agentic coding tools (e.g. `claude`)

```
{category}/{appName}/
├── {appName}.go           # App type with methods
└── contents/              # Template files and assets (optional, embedded via //go:embed)
    ├── file.conf          # Regular files (copied as-is)
    └── file.tmpl          # Go templates (processed, extension removed)
```

## App Architecture

Apps are plain types with optional capabilities, defined in the `app` package. Every app has `Name() string`. Everything else is opt-in:

- `app.Installer`: `Install(ctx *app.Context) error`
- `app.FileGenerator`: `Generate(ctx *app.Context) (*app.GenerateResult, error)`, no side effects; `diff` uses it
- `app.FileSyncer`: `Sync(ctx *app.Context) error`
- `app.Cleaner`: `Clean(ctx *app.Context) error`
- `app.EnvProvider`: `Env() (*app.EnvSetup, error)` for variables, PATH entries, aliases, init scripts
- `app.AgentConfigProvider`: `AgentConfig() app.AgentConfig` for LSP plugins, sandbox hosts and paths, safe commands

`app.Context` carries `OutDir`, `Profile` and `Styles` (theme, opacity, gaps). Agents implement `app.Agent` instead: `Generate(ctx, agents)` and `Sync(ctx, agents)` with an `app.AgentContext` holding every app's `AgentConfig`.

There is no per-app enabled switch: an app is active when a profile registers it.

## Creating a New App

### Step 1: Gather Requirements

Ask the user:
1. **Category**: `languages/`, `programs/` or `agents/`? (always ask first)
2. **App name**
3. **Installation**: brew formula or cask, apt package, GitHub release?
4. **File syncing**: does it sync config files, and to which destination (e.g. `~/.config/glow/`)?
5. **Template data**: which variables do the templates need (usually `ctx.Styles`)?
6. **Remote files**: any downloads (plugins) to fetch in `Sync`?
7. **Environment**: variables, aliases or init scripts?
8. **Agent config**: LSP plugins, sandbox domains or write paths for agentic tools?
9. **Personal values**: anything user-specific must be an `Options` field with an empty default, never hardcoded.

### Step 2: Create the Go File

`{category}/{appName}/{appName}.go`:

#### Minimal App

```go
package {appName}

type App struct{}

func New() *App {
	return &App{}
}

func (a *App) Name() string {
	return "{appName}"
}
```

#### App with Installation

Prefer `pkg.Install`: it picks brew on macOS, then apt or a GitHub release on Linux, and honours `upgrade`.

```go
package {appName}

import (
	"fmt"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/pkg"
)

var spec = pkg.Spec{
	Brew: "{packageName}",
	Apt:  "{packageName}",
	Bin:  "{binaryName}",
	Release: &pkg.Release{
		Repo:  "{owner}/{repo}",
		Asset: `{asset-regex-with-{arch}}`,
	},
}

func (a *App) Install(ctx *app.Context) error {
	if err := pkg.Install(spec); err != nil {
		return fmt.Errorf("failed to install {appName}: %w", err)
	}

	return nil
}
```

For macOS-only apps, `util.InstallBrewPackage(name, isCask)` and `util.AddTap(tap)` are also available.

#### App with File Syncing

`Generate` renders into `ctx.OutDir`; `Sync` calls it and writes the result.

```go
package {appName}

import (
	"embed"
	"fmt"

	"github.com/mole-squad/shizuku/app"
)

//go:embed all:contents
var contents embed.FS

func (a *App) Generate(ctx *app.Context) (*app.GenerateResult, error) {
	data := map[string]any{
		"Styles": ctx.Styles,
	}

	fileMap, err := app.GenerateAppFiles("{appName}", contents, data, ctx.OutDir)
	if err != nil {
		return nil, fmt.Errorf("failed to generate app files: %w", err)
	}

	return &app.GenerateResult{
		FileMap: fileMap,
		DestDir: "{destinationPath}",
	}, nil
}

func (a *App) Sync(ctx *app.Context) error {
	result, err := a.Generate(ctx)
	if err != nil {
		return err
	}

	if err := app.SyncAppFiles(result.FileMap, result.DestDir); err != nil {
		return fmt.Errorf("failed to sync app files: %w", err)
	}

	return nil
}
```

#### Remote Files

Fetch remote files in `Sync` only, never in `Generate`:

```go
remoteFiles := map[string]string{
	"plugins/file.wasm": "https://example.com/file.wasm",
}
pluginMap, err := app.FetchRemoteAppFiles(ctx.OutDir, "{appName}", remoteFiles)
if err != nil {
	return fmt.Errorf("failed to fetch remote files: %w", err)
}
maps.Copy(result.FileMap, pluginMap)
```

#### App with Environment Variables

```go
func (a *App) Env() (*app.EnvSetup, error) {
	return &app.EnvSetup{
		Variables: []app.EnvVar{
			{Key: "EDITOR", Value: "hx"},
		},
		Aliases: []app.Alias{
			{Name: "ls", Command: "lsd", Requires: "lsd"},
		},
	}, nil
}
```

Set `Requires` on an alias whose binary is optional so the shell stays usable if the install failed. Aliases that are only a matter of taste do not belong in the library: expose them through an `Options` field (see `terminal.Options{Aliases}`).

#### Options for Personal Values

Anything that differs per user (identities, hosts, wallpapers, window rules) is an `Options` struct passed to `New(opts Options)`, whose zero value does nothing. See `programs/aerospace` (`Rules`) and `programs/desktoppr` (`Wallpaper`, `Files`).

### Step 3: Agent Config (optional)

If agentic tools need to install LSP plugins, allow sandbox domains or write to specific paths, implement `app.AgentConfigProvider`:

```go
func (a *App) AgentConfig() app.AgentConfig {
	return app.AgentConfig{
		Plugins:               []string{"my-lsp@claude-plugins-official"},
		SandboxAllowedDomains: []string{"my-package-registry.example"},
		SandboxAllowWrite:     []string{"~/.cache/my-tool"},
	}
}
```

The builder collects this from every app in the active profile and passes it to agents. No agent code changes when an app declares its requirements.

### Step 4: Register the App

The library keeps no central registry. A consumer registers the app in its own `main.go` through the Builder:

```go
b := shizuku.New(
	shizuku.WithPrograms({appName}.New()),
)
```

`shizuku.WithLanguages`, `shizuku.WithPrograms` and `shizuku.WithAgents` match the three categories, and `shizuku.WithProfile(name, ...)` scopes them to a named profile. `examples/minimal/main.go` is a working consumer. Tell the user to add the new app to their consumer's profile.

### Step 5: Build and Test

```bash
task build
task test
task lint
```

Add a test only for behaviour: generated output, option defaults, merge or parsing logic. Do not test constants or restate the code.

## Adding Template Files

1. Ask for the file path relative to `contents/`.
2. Ask whether it needs variable substitution; if so use the `.tmpl` extension (removed in the output).
3. Add the variables to the `data` map in `Generate`.

Example `contents/config.conf.tmpl`:

```
theme = "{{ .Styles.Theme.Name }}"
```

## Modifying Existing Apps

1. Read the current Go file to understand the structure.
2. List `contents/` if there is one.
3. Make the requested change while keeping the app's pattern.
4. Keep every interface the app already implements working.

## Important Notes

- **No comments**: don't add comments unless explicitly requested
- **Error wrapping**: always use `fmt.Errorf("context: %w", err)`
- **Template extension**: `.tmpl` files are processed and the extension is removed
- **Side effects**: installs, downloads and exec belong in `Install()`, `Sync()` or `Clean()`, not `Generate()`
- **Constructor**: `New()` returns `*App`, or `New(opts Options)` when the app has options
- **No personal data**: this repo may be public
- **Utilities**: check `util/` (files, JSON maps, brew, exec, color) before writing helpers
