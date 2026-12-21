---
name: claude-config
description: Use when the user wants to add or remove allowed commands, plugins, env vars, MCP servers, or other fields in Claude Code settings managed by shizuku. Use when they say things like "add X to my allowed commands", "add plugin Y", "add MCP server Z", or "set env var W".
---

# Claude Config Manager

The shizuku `claude` app (`agents/claude/claude.go`) generates `~/.claude/settings.json`, `~/.claude/CLAUDE.md` and parts of `~/.claude.json`. Never edit those files by hand; change the source below, then preview with your consumer binary's `diff` command and apply with its `sync`.

The settings are values passed to `claude.New(claude.Options{...})` by a consumer, so most changes happen in your consumer's data package (wherever it builds `claude.Options`). The library itself only defines the fields and the defaults.

| Change | Where |
|---|---|
| Always-on plugin, default-off plugin, marketplace, mod | your consumer's `claude.Options` (`AlwaysOnPlugins`, `DefaultOffPlugins`, `Marketplaces`, `Mods`) |
| MCP server (user scope) | your consumer's `claude.Options.UserMcpServers`; use `${VAR}` placeholders for secrets, never values |
| Plugins, allow rules, sandbox paths that belong to a language or program | that app's `AgentConfig()` (e.g. `languages/golang/golang.go`); `Plugins` are enabled, `DefaultOffPlugins` are registered but written as `false` |
| Allowed / denied Bash commands, tool permissions | `AllowedBashCommands` (`"cmd sub:*"`, wrapped as `Bash(...)`), `AllowedToolPermissions`, `DeniedBashCommands` in `claude.Options` |
| Env vars, default permission mode, advisor model, skill on/off, global config | `Env`, `DefaultMode`, `AdvisorModel`, `SkillOverrides`, `GlobalConfig` in `claude.Options` |
| Global CLAUDE.md | `claude.Options.ClaudeMD` (the text your consumer embeds or builds) |
| Remote workspaces | `claude.Options.Remote` (skips the sandbox, the `disableClaudeAiConnectors` deletion and `~/.claude.json`) |

A change to the library's own defaults or to an app's `AgentConfig()` is a code change here: run `task build`, `task test` and `task lint`. Keep every value generic; anything personal belongs in the consumer.

## Removing things

Merges into `settings.json` are additive: `enabledPlugins`, `permissions.allow`/`deny` and `extraKnownMarketplaces` entries the data no longer declares stay in the live file. After removing one from the data:

- Plugin: `claude plugin uninstall <name>@<marketplace>`
- Marketplace: `claude plugin marketplace remove <name>`
- Allow/deny rule: delete it from `~/.claude/settings.json` by hand
- MCP server: sync never removes servers from `~/.claude.json`. Delete the entry under `mcpServers` there, or run `claude mcp remove -s user NAME`

## Verify

Run `task test` for library changes, then your consumer's `diff` and check only the intended keys change.
