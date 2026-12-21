package aerospace

import (
	"embed"
	"fmt"
	"strings"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/util"
)

//go:embed all:contents
var contents embed.FS

type AppWorkspace struct {
	AppID        string
	Workspace    string
	FocusFollows bool
}

type WorkspaceMonitor struct {
	Workspace string
	Monitors  []string
}

type WorkspaceKey struct {
	Key          string
	Workspace    string
	FocusFollows bool
}

type Binding struct {
	Key       string
	Commands  []string
	Multiline bool
}

type Mode struct {
	Name   string
	Groups [][]Binding
}

type Options struct {
	Keys              []WorkspaceKey
	Bindings          []Binding
	BindingsAfterKeys []Binding
	Modes             []Mode
	Workspaces        []AppWorkspace
	Floating          []string
	Monitors          []WorkspaceMonitor
}

func (b Binding) render() string {
	quoted := make([]string, len(b.Commands))
	for i, c := range b.Commands {
		quoted[i] = "'" + c + "'"
	}
	switch {
	case len(quoted) == 1:
		return b.Key + " = " + quoted[0]
	case b.Multiline:
		return b.Key + " = [\n  " + strings.Join(quoted, ",\n  ") + "\n]"
	default:
		return b.Key + " = [ " + strings.Join(quoted, ", ") + " ]"
	}
}

func renderBindings(bindings []Binding) []string {
	out := make([]string, len(bindings))
	for i, b := range bindings {
		out[i] = b.render()
	}
	return out
}

func renderModes(modes []Mode) []string {
	out := make([]string, len(modes))
	for i, m := range modes {
		groups := make([]string, len(m.Groups))
		for j, g := range m.Groups {
			groups[j] = strings.Join(renderBindings(g), "\n")
		}
		out[i] = "[mode." + m.Name + ".binding]\n" + strings.Join(groups, "\n\n") + "\n"
	}
	return out
}

type App struct {
	opts Options
}

func New(opts Options) *App {
	return &App{opts: opts}
}

func (a *App) Name() string {
	return "aerospace"
}

func (a *App) Install(ctx *app.Context) error {
	if err := util.AddTap("nikitabobko/tap"); err != nil {
		return fmt.Errorf("failed to add tap: %w", err)
	}

	if err := util.InstallBrewPackage("aerospace", true); err != nil {
		return fmt.Errorf("failed to install aerospace: %w", err)
	}

	return nil
}

func (a *App) Generate(ctx *app.Context) (*app.GenerateResult, error) {
	data := map[string]any{
		"Gaps":              ctx.Styles.Gaps,
		"GapOverride":       ctx.Styles.GapOverride,
		"Keys":              a.opts.Keys,
		"Bindings":          renderBindings(a.opts.Bindings),
		"BindingsAfterKeys": renderBindings(a.opts.BindingsAfterKeys),
		"Modes":             renderModes(a.opts.Modes),
		"Workspaces":        a.opts.Workspaces,
		"Floating":          a.opts.Floating,
		"Monitors":          a.opts.Monitors,
	}

	fileMap, err := app.GenerateAppFiles("aerospace", contents, data, ctx.OutDir)
	if err != nil {
		return nil, fmt.Errorf("failed to generate app files: %w", err)
	}

	return &app.GenerateResult{
		FileMap: fileMap,
		DestDir: "~/.config/aerospace/",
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
