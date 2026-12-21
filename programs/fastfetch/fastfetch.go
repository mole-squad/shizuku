package fastfetch

import (
	"embed"
	"fmt"
	"os"
	"path"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/util"
)

//go:embed all:contents
var contents embed.FS

type Logo struct {
	Name string
	Data []byte
}

type Options struct {
	Logo Logo
}

type App struct {
	opts Options
}

func New(opts Options) *App {
	return &App{opts: opts}
}

func (a *App) Name() string {
	return "fastfetch"
}

func (a *App) Install(ctx *app.Context) error {
	if err := util.InstallBrewPackage("fastfetch", false); err != nil {
		return fmt.Errorf("failed to install fastfetch: %w", err)
	}

	return nil
}

func (a *App) Generate(ctx *app.Context) (*app.GenerateResult, error) {
	logoName := path.Base(a.opts.Logo.Name)
	if a.opts.Logo.Name == "" || len(a.opts.Logo.Data) == 0 {
		logoName = ""
	}

	data := map[string]any{
		"Colors":   ctx.Styles.Theme.Colors,
		"LogoName": logoName,
	}

	fileMap, err := app.GenerateAppFiles("fastfetch", contents, data, ctx.OutDir)
	if err != nil {
		return nil, fmt.Errorf("failed to generate app files: %w", err)
	}

	if logoName != "" {
		logoPath := path.Join(ctx.OutDir, "fastfetch", logoName)
		if err := os.WriteFile(logoPath, a.opts.Logo.Data, 0o644); err != nil {
			return nil, fmt.Errorf("failed to write fastfetch logo: %w", err)
		}
		fileMap[logoName] = logoPath
	}

	return &app.GenerateResult{
		FileMap: fileMap,
		DestDir: "~/.config/fastfetch/",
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

func (a *App) Env() (*app.EnvSetup, error) {
	return &app.EnvSetup{
		PostInitScripts: []string{"fastfetch"},
	}, nil
}
