package aerospace

import (
	"embed"
	"fmt"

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

type Options struct {
	Keys          []WorkspaceKey
	TermWorkspace string
	TermMoveKey   string
	Workspaces    []AppWorkspace
	Floating      []string
	Monitors      []WorkspaceMonitor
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
		"Gaps":          ctx.Styles.Gaps,
		"GapOverride":   ctx.Styles.GapOverride,
		"Keys":          a.opts.Keys,
		"TermWorkspace": a.opts.TermWorkspace,
		"TermMoveKey":   a.opts.TermMoveKey,
		"Workspaces":    a.opts.Workspaces,
		"Floating":      a.opts.Floating,
		"Monitors":      a.opts.Monitors,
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
