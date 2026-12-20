package desktoppr

import (
	"fmt"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/util"
)

type App struct{}

func New() *App {
	return &App{}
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
	return &app.GenerateResult{}, nil
}

func (a *App) Sync(ctx *app.Context) error {
	return nil
}
