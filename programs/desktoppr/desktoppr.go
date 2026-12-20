package desktoppr

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/util"
)

const configDir = "~/.config/desktoppr/"

// Options configures the wallpaper. The zero value sets no wallpaper.
type Options struct {
	// Wallpaper is an absolute or ~ path, or a file name inside ~/.config/desktoppr/
	// (where Files are synced). Empty means Sync leaves the wallpaper alone.
	Wallpaper string
	// Files holds image files to sync into ~/.config/desktoppr/, laid out under a
	// "contents" directory like every other app's embedded files. Optional.
	Files fs.FS
}

type App struct {
	opts Options
}

func New(opts Options) *App {
	return &App{opts: opts}
}

func (a *App) Name() string {
	return "desktoppr"
}

func (a *App) Install(ctx *app.Context) error {
	if err := util.InstallBrewPackage("desktoppr", true); err != nil {
		return fmt.Errorf("failed to install desktoppr: %w", err)
	}

	return nil
}

func (a *App) Generate(ctx *app.Context) (*app.GenerateResult, error) {
	if a.opts.Files == nil {
		return &app.GenerateResult{}, nil
	}

	fileMap, err := app.GenerateAppFiles("desktoppr", a.opts.Files, nil, ctx.OutDir)
	if err != nil {
		return nil, fmt.Errorf("failed to generate desktoppr files: %w", err)
	}

	return &app.GenerateResult{
		FileMap: fileMap,
		DestDir: configDir,
	}, nil
}

func (a *App) Sync(ctx *app.Context) error {
	result, err := a.Generate(ctx)
	if err != nil {
		return err
	}

	if len(result.FileMap) > 0 {
		if err := app.SyncAppFiles(result.FileMap, result.DestDir); err != nil {
			return fmt.Errorf("failed to sync desktoppr files: %w", err)
		}
	}

	if a.opts.Wallpaper == "" {
		return nil
	}

	wallpaper := a.opts.Wallpaper
	if !filepath.IsAbs(wallpaper) && !strings.HasPrefix(wallpaper, "~") {
		wallpaper = configDir + wallpaper
	}

	expandedPath, err := util.NormalizeFilePath(wallpaper)
	if err != nil {
		return fmt.Errorf("failed to expand wallpaper path: %w", err)
	}

	return setWallpaper(expandedPath)
}

var setWallpaper = func(path string) error {
	output, err := exec.Command("desktoppr", path).CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to set wallpaper: %w\nOutput: %s", err, output)
	}
	return nil
}
