package shizuku

import (
	"fmt"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/mole-squad/shizuku/app"
)

func mergeNamed[T app.Named](base, overlay []T) []T {
	idx := map[string]int{}
	out := make([]T, 0, len(base)+len(overlay))
	for _, a := range base {
		idx[a.Name()] = len(out)
		out = append(out, a)
	}
	for _, a := range overlay {
		if i, ok := idx[a.Name()]; ok {
			out[i] = a
		} else {
			idx[a.Name()] = len(out)
			out = append(out, a)
		}
	}
	return out
}

func (b *Builder) activeProfile() (Profile, error) {
	if b.opts.Profile == "" {
		return b.base, nil
	}

	chain := []*Profile{}
	seen := map[string]bool{}
	for name := b.opts.Profile; name != ""; {
		if seen[name] {
			return Profile{}, fmt.Errorf("profile cycle detected at %q", name)
		}
		seen[name] = true
		p, ok := b.profiles[name]
		if !ok {
			return Profile{}, fmt.Errorf("unknown profile %q (known: %s)", name, strings.Join(b.profileNames(), ", "))
		}
		chain = append(chain, p)
		name = p.Extends
	}

	out := b.base
	for i := len(chain) - 1; i >= 0; i-- {
		out = Profile{
			Languages: mergeNamed(out.Languages, chain[i].Languages),
			Programs:  mergeNamed(out.Programs, chain[i].Programs),
			Agents:    mergeNamed(out.Agents, chain[i].Agents),
		}
	}
	return out, nil
}

func (b *Builder) profileNames() []string {
	names := make([]string, 0, len(b.profiles))
	for name := range b.profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (b *Builder) makeContext(outDir string) *app.Context {
	return &app.Context{
		OutDir:  outDir,
		Profile: b.opts.Profile,
		Styles:  b.styles,
	}
}

func (b *Builder) resolveOutDir() (string, error) {
	outDir := b.opts.OutDir
	if outDir == "" {
		outDir = path.Join("out", fmt.Sprintf("%v", time.Now().Unix()))
	}
	if err := os.MkdirAll(outDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("error creating output dir: %w", err)
	}
	return outDir, nil
}
