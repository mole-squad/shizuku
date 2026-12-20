package shizuku

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mole-squad/shizuku/app"
)

func (b *Builder) Sync(ctx context.Context) error {
	outDir, err := b.resolveOutDir()
	if err != nil {
		return err
	}
	appCtx := b.makeContext(outDir)
	profile, err := b.activeProfile()
	if err != nil {
		return err
	}

	for _, p := range profile.Programs {
		if err := syncProgram(p, appCtx); err != nil {
			return err
		}
	}

	agentCtx := collectAgentContext(profile)
	for _, a := range profile.Agents {
		slog.Info("app syncing", "appName", a.Name())
		if err := a.Sync(appCtx, agentCtx); err != nil {
			return fmt.Errorf("could not sync %s: %w", a.Name(), err)
		}
		slog.Info("app synced", "appName", a.Name())
	}

	return b.syncEnv(profile, outDir)
}

func syncProgram(p app.Program, ctx *app.Context) error {
	syncer, ok := p.(app.FileSyncer)
	if !ok {
		return nil
	}
	slog.Info("app syncing", "appName", p.Name())
	if err := syncer.Sync(ctx); err != nil {
		return fmt.Errorf("could not sync %s: %w", p.Name(), err)
	}
	slog.Info("app synced", "appName", p.Name())
	return nil
}
