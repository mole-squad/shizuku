package shizuku

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/pkg"
)

func installStep(named app.Named, appCtx *app.Context) func() error {
	if installer, ok := named.(app.Installer); ok {
		return func() error { return installer.Install(appCtx) }
	}
	return nil
}

func cleanStep(named app.Named, appCtx *app.Context) func() error {
	if cleaner, ok := named.(app.Cleaner); ok {
		return func() error { return cleaner.Clean(appCtx) }
	}
	return nil
}

func (b *Builder) Install(ctx context.Context, only ...string) error {
	return b.runApps("install", only, installStep)
}

func (b *Builder) Clean(ctx context.Context, only ...string) error {
	return b.runApps("clean", only, cleanStep)
}

func (b *Builder) Upgrade(ctx context.Context, only ...string) error {
	if err := pkg.SetUpgrade(true); err != nil {
		return fmt.Errorf("failed to enable upgrade mode: %w", err)
	}
	defer pkg.SetUpgrade(false)
	return b.runApps("upgrade", only, installStep)
}

func (b *Builder) runApps(verb string, only []string, step func(app.Named, *app.Context) func() error) error {
	outDir, err := b.resolveOutDir()
	if err != nil {
		return err
	}
	appCtx := b.makeContext(outDir)
	profile, err := b.activeProfile()
	if err != nil {
		return err
	}

	if len(only) > 0 {
		statuses, err := b.List()
		if err != nil {
			return err
		}
		var known []string
		for _, s := range statuses {
			known = append(known, s.Name)
		}
		for _, name := range only {
			if !slices.Contains(known, name) {
				return fmt.Errorf("unknown app %q; known apps: %s", name, strings.Join(known, ", "))
			}
		}
	}

	install := func(named app.Named) error {
		if len(only) > 0 && !slices.Contains(only, named.Name()) {
			return nil
		}
		run := step(named, appCtx)
		if run == nil {
			return nil
		}
		slog.Info("running "+verb, "appName", named.Name())
		if err := run(); err != nil {
			return fmt.Errorf("failed to %s %s: %w", verb, named.Name(), err)
		}
		slog.Info(verb+" complete", "appName", named.Name())
		return nil
	}

	var errs []error
	for _, l := range profile.Languages {
		if err := install(l); err != nil {
			slog.Error(verb+" failed", "appName", l.Name(), "err", err)
			errs = append(errs, err)
		}
	}
	for _, p := range profile.Programs {
		if err := install(p); err != nil {
			slog.Error(verb+" failed", "appName", p.Name(), "err", err)
			errs = append(errs, err)
		}
	}
	for _, a := range profile.Agents {
		if err := install(a); err != nil {
			slog.Error(verb+" failed", "appName", a.Name(), "err", err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

type AppStatus struct {
	Name     string
	Category string
}

func (b *Builder) List() ([]AppStatus, error) {
	profile, err := b.activeProfile()
	if err != nil {
		return nil, err
	}
	statuses := make([]AppStatus, 0, len(profile.Languages)+len(profile.Programs)+len(profile.Agents))
	for _, l := range profile.Languages {
		statuses = append(statuses, AppStatus{Name: l.Name(), Category: "language"})
	}
	for _, p := range profile.Programs {
		statuses = append(statuses, AppStatus{Name: p.Name(), Category: "program"})
	}
	for _, a := range profile.Agents {
		statuses = append(statuses, AppStatus{Name: a.Name(), Category: "agent"})
	}
	return statuses, nil
}
