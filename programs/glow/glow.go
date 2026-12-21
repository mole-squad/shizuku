package glow

import (
	"embed"
	"fmt"
	"os"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/util"
)

//go:embed all:contents
var contents embed.FS

type Options struct {
	ThemeName string
}

type App struct {
	opts Options
}

func New(opts Options) *App {
	return &App{opts: opts}
}

func (a *App) Name() string {
	return "glow"
}

func (a *App) Install(ctx *app.Context) error {
	if err := util.InstallBrewPackage("glow", false); err != nil {
		return fmt.Errorf("failed to install glow: %w", err)
	}

	return nil
}

func (a *App) Generate(ctx *app.Context) (*app.GenerateResult, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	themeName := a.opts.ThemeName
	if themeName == "" {
		themeName = ctx.Styles.Theme.Name
	}

	data := map[string]any{
		"Styles":    ctx.Styles,
		"HomeDir":   homeDir,
		"ThemeName": themeName,
	}

	fileMap, err := app.GenerateAppFiles("glow", contents, data, ctx.OutDir)
	if err != nil {
		return nil, fmt.Errorf("failed to generate app files: %w", err)
	}

	if file, ok := fileMap["style.json"]; ok {
		delete(fileMap, "style.json")
		fileMap[themeName+".json"] = file
	}

	return &app.GenerateResult{
		FileMap: fileMap,
		DestDir: "~/Library/Preferences/glow/",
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
