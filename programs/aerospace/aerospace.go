package aerospace

import (
	"embed"
	"fmt"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/util"
)

//go:embed all:contents
var contents embed.FS

type Rule struct {
	AppID        string
	Workspace    string
	Floating     bool
	FocusFollows bool
}

func (r Rule) Commands() []string {
	var cmds []string
	if r.Floating {
		cmds = append(cmds, "layout floating")
	}
	if r.Workspace != "" {
		move := "move-node-to-workspace " + r.Workspace
		if r.FocusFollows {
			move += " --focus-follows-window"
		}
		cmds = append(cmds, move)
	}
	return cmds
}

type WorkspaceMonitor struct {
	Workspace string
	Monitors  []string
}

type Options struct {
	Rules    []Rule
	Monitors []WorkspaceMonitor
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
		"Gaps":        ctx.Styles.Gaps,
		"GapOverride": ctx.Styles.GapOverride,
		"Rules":       a.opts.Rules,
		"Monitors":    a.opts.Monitors,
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
