# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Shizuku is a Go library for managing dotfiles. It generates files from templates, downloads remote resources, and syncs everything to the appropriate destinations. Consumers compose their own binary by instantiating a `shizuku.Builder`, registering apps from this library (or their own), and supplying their own data (theme, options, identities).

Apps are organized into three categories: `languages/` (toolchains), `programs/` (regular programs) and `agents/` (agentic coding tools). Install and upgrade run in that order, so later categories can consume what earlier ones set up. Sync writes the programs' files first, then the agents' (which receive every app's `AgentConfig`), then the shell env files.

The library holds no personal data: anything user-specific (identities, wallpapers, window rules, aliases, hosts, marketplaces) is an option an app takes, with an empty default. `examples/minimal` is a small consumer that proves the public API; real consumers live in their own repos and `go get github.com/mole-squad/shizuku`.

## Development Commands

Always use `task <target>` to build, test, lint and format: never `go build`, `go test`, `go vet`, `go fmt` or `golangci-lint` directly.

- `task build`: compile every package, including `examples/minimal`
- `task test`: run the tests (`task test -- -run Name` passes arguments to `go test`)
- `task lint`: `go vet`
- `task fmt`, `task tidy`

There is no `run` task: the library has no binary of its own. To try an app, build a consumer that registers it and run that binary's `diff` before `sync`.

## Code Architecture

The Builder (`shizuku.go`, `profile.go`, `sync.go`, `apps.go`, `env.go`, `cli.go`) drives the `app` interfaces. An app is a type with `Name() string` that implements whichever of these it needs:

- `Installer`: `Install(ctx *app.Context) error`
- `FileGenerator`: `Generate(ctx) (*app.GenerateResult, error)`, which renders files without side effects (`diff` uses it)
- `FileSyncer`: `Sync(ctx) error`, which writes the files to their destinations
- `Cleaner`: `Clean(ctx) error`
- `EnvProvider`: `Env() (*app.EnvSetup, error)` for shell variables, PATH entries, aliases and init scripts
- `AgentConfigProvider`: `AgentConfig() app.AgentConfig`

Agents (`app.Agent`) implement `Generate(ctx, agents)` and `Sync(ctx, agents)` and receive an `app.AgentContext` with the `AgentConfig` of every app in the active profile. They may implement `app.ContextualEnvProvider` (`Env(agents)`) too.

Side effects like remote resource fetching or exec commands belong in an app's `Sync()` or `Install()` only, not in `Generate()`. Files in an app's embedded `contents/` ending in `.tmpl` are expanded with Go `text/template` (no HTML escaping) and lose the extension; other files are copied as-is. Use the `/app` skill to add or change an app.

### Declaring Agent Requirements

Any app, language, program or otherwise, may declare what agentic coding tools need to support it by implementing `AgentConfigProvider`:

```go
func (a *App) AgentConfig() app.AgentConfig {
    return app.AgentConfig{
        Plugins:               []string{"rust-analyzer-lsp@claude-plugins-official"},
        SandboxAllowedDomains: []string{"crates.io", "docs.rs"},
        SandboxAllowWrite:     []string{"~/.cargo", "~/.rustup"},
    }
}
```

`ShellInitScripts` lists shell init lines the agent's shells need; agents implementing `app.ContextualEnvProvider` receive them when the env files are generated. The builder collects every app's `AgentConfig()` before agents run, so language- and tool-specific data stays out of agent code; see `agents/claude/claude.go` for an example.

### OpenCode

`AgentConfig.SafeBashCommands` lists commands that are safe to run unprompted in an agent with no sandbox: read-only commands and `task build|test|lint|fmt`. Adding one is a permission decision. `AllowedBashCommands` is what Claude takes in addition; `agents/opencode` never reads it, so a new `AllowedBashCommands` entry asks in OpenCode until it moves to Safe. `agents/opencode` renders Safe as allows into `~/.config/opencode/opencode.jsonc` (`PREFIX:*` becomes `PREFIX *`), `SandboxExcludedCommands` as asks before them, so a Safe entry beats a matching exclusion, and `Options.DeniedBashCommands` as denies, last, because OpenCode applies rules in file order and the last match wins. The secret patterns for read and edit and the guard asks (redirects, `--output`, `--watch`, ...) are OpenCode-only and live in `contents/opencode.jsonc.tmpl`. The provider takes its base URL and API key through `Options`; pass `{env:...}` placeholders, never values.

## Cleaning Caches

`clean [app...]` in a consumer binary runs `Clean(ctx)` on every app in the profile that implements `app.Cleaner` (or only the named ones), printing what each deletes and its size. It has no dry-run flag because `diff` is the only preview command; a Cleaner prints its plan, then deletes. Only caches the tool already knows about belong in a `Clean()`. The `golang` app's `Clean()` (constants in `languages/golang/cache.go`) covers the Go build cache (`go clean -cache` over `cacheLimitBytes`, 20 GB), the golangci-lint cache (over `lintCacheLimitBytes`, 5 GB; skipped if it is not installed) and `go-build*` directories in the OS temp dir not modified for `tempDirMaxAge` (24 h). Nothing runs it on a timer.

## Installing Packages

Use `pkg.Install(pkg.Spec{...})` in an app's `Install()`. A spec lists every source; the first that applies wins (brew on macOS; apt, then GitHub release on Linux):

```go
pkg.Spec{
    Brew: "lsd", Apt: "lsd", Bin: "lsd",
    Release: &pkg.Release{Repo: "lsd-rs/lsd", Asset: `lsd-v[0-9.]+-{arch}-unknown-linux-gnu\.tar\.gz`},
}
```

`upgrade` re-runs every app's `Install()` with the installer in upgrade mode (`pkg.SetUpgrade`). In this mode installed brew packages are upgraded, apt packages are upgraded with `--only-upgrade`, and binaries installed from GitHub releases are reinstalled from the latest release. Packages that aren't installed are skipped. Steps in `Install()` that don't go through `pkg` (e.g. `go install`, git clones) run exactly as they do for `install`, unless the app checks `pkg.Upgrading()`. `pkg.Run` is the shared command runner (`util.Run` wraps it), `pkg.SelfUpdate(repo, project)` updates a consumer's own release binary, and `util.CloneOrPull` shallow-clones or pulls a source checkout.

`util.InstallBrewPackage(name, isCask)` remains for macOS-only apps. Aliases that depend on an optional binary should set `Requires` so the shell stays usable if the install failed.

## Themes

`styles.ThemeColors` has a 16-color terminal `Palette` and role fields (`Keyword`, `String`, `Path`, `Added`, ...). Terminal palettes read `Palette`; everything else reads roles. `styles.WithTheme` fills empty roles from the palette. Themes are written by hand in `styles/themes/` and every one must be listed in `styles/themes/themes.go` (`themes.All`), which the tests check. The library sets no default theme: a consumer picks one with `shizuku.WithStyles(styles.New(styles.WithTheme(...)))`.

## Profiles

The base profile (the apps passed straight to `shizuku.New`) should work on any supported OS, macOS and Debian/Ubuntu alike. Put macOS-only apps in a named profile added with `shizuku.WithProfile`, and build on another profile with `shizuku.Extends`. A consumer can make a remote-workspace variant by setting `claude.Options.Remote`, which skips the sandbox, the `disableClaudeAiConnectors` deletion and `~/.claude.json`.

## Managing Shared Claude Code Settings

The `claude` app manages `~/.claude/settings.json` with additive merges for `enabledPlugins` and `permissions.allow`: removing an entry from the data leaves it in the live file, so a dropped plugin also needs `claude plugin uninstall <name>@<marketplace>` and a dropped allow rule a hand edit. To add allowed commands, plugins or other managed fields, use the `/claude-config` skill. A declared marketplace's `source` (`repo`, `path`, `ref`) in `extraKnownMarketplaces` is rewritten on every sync; other keys of that entry, and marketplaces the data doesn't declare, are kept.

Claude Code mods are plugins, so `claude.Options.Mods` takes `app.Mod` entries. Each one registers its marketplace (which defaults to the mod name), enables `<name>@<marketplace>`, and merges `Options` into `pluginConfigs.<id>.options`. Option keys the mod doesn't set keep whatever the user picked in `/config`. `ThemeOptions` derives options from the shizuku theme, and explicit `Options` override them.

MCP servers go in user scope: `claude.Options.UserMcpServers` and an app's `AgentConfig.UserMcpServers` are merged into `mcpServers` in `~/.claude.json`. Use `${VAR}` placeholders for secrets, never values. Sync only adds or updates servers there and never removes one from user scope: a server dropped from the data stays live until you delete it from `~/.claude.json` or run `claude mcp remove -s user NAME`. Plugins declared in `Plugins` (apps) or `AlwaysOnPlugins` are enabled in every session. Plugins listed in `DefaultOffPlugins` (an app's `AgentConfig` or `claude.Options`) keep their marketplace registered but are written as `false` on every sync, overwriting a user-scope `true`, unless the same plugin is also declared enabled elsewhere; the golang, typescript, rust, lua and swift apps declare their LSP plugin this way. Turn one on for a project or session with `claude plugin enable <name>@<marketplace> --scope project` (or `local`); a user-scope enable is reverted by the next sync. `DisableClaudeAiConnectors` sets `disableClaudeAiConnectors`.

The claude app also generates a Claude Code custom theme at `~/.claude/themes/shizuku.json` (base `light`/`dark` from `Theme.Type`, token overrides from `ThemeColors`; see `agents/claude/theme.go`) and selects it with `"theme": "custom:shizuku"` in settings.json.

## The utena App

`programs/utena` installs the `utena` CLI from its `main` branch and registers the `utena` marketplace (`mole-squad/utena`, ref `main`) with the `utena@utena` plugin wherever the app is enabled. `Sync` also writes `~/.config/utena/theme.json` from `programs/utena/contents/theme.json.tmpl`. It lets `utena` out of Claude's sandbox (`SandboxExcludedCommands`) and contributes a few `SafeBashCommands`.

- `Options.ServerURL` is where the CLI finds a server. `Sync` sets only `client.server` in utena's `config.json` (a read-modify-write: other keys, the file mode and the token file are kept; an up-to-date file is not rewritten). Empty writes nothing. The consumer decides where the value comes from; tokens never belong in a consumer's repo.
- With a `ServerURL`, `AgentConfig` also adds its host (no port, scheme or path) to `SandboxAllowedDomains`. Only a named host is added: an unset, scheme-less, malformed, host-less or non-http(s) URL, an IP literal, `localhost` and names with a trailing dot, an underscore or non-ASCII characters add nothing (fail closed). The host is stored as typed and never logged; a host that changed stays in the live file until removed by hand.
- `Options.SQLite` runs a local server: `Generate` writes the LaunchAgents `sh.shizuku.utena-server`, `sh.shizuku.utena-dolt` (`dolt sql-server` on loopback) and `sh.shizuku.utena-bd` (the `utena server bd` sidecar), and `Sync` places them without touching launchd. `Install` installs `dolt` and `bd`, then loads each agent with `launchctl bootstrap` if it isn't loaded and reloads it only when the plist differs from the copy kept in `~/.config/shizuku/<label>.loaded.plist`. Dolt's root user has no password, so never widen its host. If a reload fails, run `install` again.

## Coding Style

### Comments
Do not add comments unless explicitly asked.

### Use Existing Utilities
Check the `util` package for an existing helper before writing file operations or other common tasks.

### Errors
Wrap every returned error with context: `fmt.Errorf("descriptive context: %w", err)`.

### No Personal Data
This repo may be public. Never commit identities, hosts, tokens, wallpapers, personal app choices or paths under a home directory. Make a value an option with an empty default instead.
