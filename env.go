package shizuku

import (
	"fmt"

	"github.com/mole-squad/shizuku/app"
)

func collectAgentContext(profile Profile) app.AgentContext {
	providers := []app.AgentConfigProvider{}
	for _, l := range profile.Languages {
		if p, ok := l.(app.AgentConfigProvider); ok {
			providers = append(providers, p)
		}
	}
	for _, p := range profile.Programs {
		if pv, ok := p.(app.AgentConfigProvider); ok {
			providers = append(providers, pv)
		}
	}
	return app.CollectAgentConfigs(providers)
}

func collectEnvSetups(profile Profile) ([]*app.EnvSetup, error) {
	envSetups := []*app.EnvSetup{}
	agentContext := collectAgentContext(profile)
	collect := func(named app.Named) error {
		var envSetup *app.EnvSetup
		var err error
		switch provider := named.(type) {
		case app.ContextualEnvProvider:
			envSetup, err = provider.Env(agentContext)
		case app.EnvProvider:
			envSetup, err = provider.Env()
		default:
			return nil
		}
		if err != nil {
			return fmt.Errorf("failed to get env setup for %s: %w", named.Name(), err)
		}
		if envSetup != nil {
			envSetups = append(envSetups, envSetup)
		}
		return nil
	}
	for _, l := range profile.Languages {
		if err := collect(l); err != nil {
			return nil, err
		}
	}
	for _, p := range profile.Programs {
		if err := collect(p); err != nil {
			return nil, err
		}
	}
	for _, a := range profile.Agents {
		if err := collect(a); err != nil {
			return nil, err
		}
	}
	return envSetups, nil
}

func (b *Builder) syncEnv(profile Profile, outDir string) error {
	envSetups, err := collectEnvSetups(profile)
	if err != nil {
		return err
	}

	envFileMap, err := app.GenerateEnvFiles(envSetups, outDir)
	if err != nil {
		return fmt.Errorf("failed to generate env files: %w", err)
	}

	if err := app.SyncAppFiles(envFileMap, "~/.config/shizuku/"); err != nil {
		return fmt.Errorf("failed to sync env files: %w", err)
	}

	return nil
}

func (b *Builder) diffEnv(profile Profile, outDir string) (*app.GenerateResult, []string, error) {
	envSetups, err := collectEnvSetups(profile)
	if err != nil {
		return nil, nil, err
	}

	envFileMap, err := app.GenerateEnvFiles(envSetups, outDir)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate env files: %w", err)
	}

	envResult := &app.GenerateResult{
		FileMap: envFileMap,
		DestDir: "~/.config/shizuku/",
	}
	envChanged, err := app.DiffAppFiles(envResult)
	if err != nil {
		return nil, nil, fmt.Errorf("could not diff env file: %w", err)
	}

	return envResult, envChanged, nil
}
