package shizuku

import (
	"context"
	"fmt"
	"log/slog"
	"sort"

	"github.com/mole-squad/shizuku/app"
)

type DiffResult struct {
	Name    string
	Changed []string
	FileMap map[string]string
}

type DiffReport struct {
	Results      []DiffResult
	TotalChanged int
	OutDir       string
}

func (b *Builder) Diff(ctx context.Context) (*DiffReport, error) {
	outDir, err := b.resolveOutDir()
	if err != nil {
		return nil, err
	}
	appCtx := b.makeContext(outDir)
	profile, err := b.activeProfile()
	if err != nil {
		return nil, err
	}

	var results []DiffResult

	for _, p := range profile.Programs {
		generator, ok := p.(app.FileGenerator)
		if !ok {
			continue
		}
		slog.Debug("generating files for diff", "appName", p.Name())
		result, err := generator.Generate(appCtx)
		if err != nil {
			return nil, fmt.Errorf("could not generate %s: %w", p.Name(), err)
		}
		changed, err := app.DiffAppFiles(result)
		if err != nil {
			return nil, fmt.Errorf("could not diff %s: %w", p.Name(), err)
		}
		if len(changed) > 0 {
			sort.Strings(changed)
			results = append(results, DiffResult{Name: p.Name(), Changed: changed, FileMap: result.FileMap})
		}
	}

	agentCtx := collectAgentContext(profile)
	for _, a := range profile.Agents {
		slog.Debug("generating files for diff", "appName", a.Name())
		result, err := a.Generate(appCtx, agentCtx)
		if err != nil {
			return nil, fmt.Errorf("could not generate %s: %w", a.Name(), err)
		}
		changed, err := app.DiffAppFiles(result)
		if err != nil {
			return nil, fmt.Errorf("could not diff %s: %w", a.Name(), err)
		}
		if len(changed) > 0 {
			sort.Strings(changed)
			results = append(results, DiffResult{Name: a.Name(), Changed: changed, FileMap: result.FileMap})
		}
	}

	envResult, envChanged, err := b.diffEnv(profile, outDir)
	if err != nil {
		return nil, err
	}
	if len(envChanged) > 0 {
		results = append(results, DiffResult{Name: "shizuku (env)", Changed: envChanged, FileMap: envResult.FileMap})
	}

	total := 0
	for _, r := range results {
		total += len(r.Changed)
	}

	return &DiffReport{Results: results, TotalChanged: total, OutDir: outDir}, nil
}
