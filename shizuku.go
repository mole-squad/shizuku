package shizuku

import (
	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/styles"
)

type Options struct {
	OutDir  string
	Profile string
	Verbose bool
}

type Profile struct {
	Extends   string
	Languages []app.Language
	Programs  []app.Program
	Agents    []app.Agent
}

type Builder struct {
	opts     Options
	styles   styles.Styles
	base     Profile
	profiles map[string]*Profile
	target   *Profile
}

type Option func(*Builder)

func WithOutDir(dir string) Option {
	return func(b *Builder) { b.opts.OutDir = dir }
}

func WithVerbose(v bool) Option {
	return func(b *Builder) { b.opts.Verbose = v }
}

func WithProfileName(name string) Option {
	return func(b *Builder) { b.opts.Profile = name }
}

func WithStyles(s styles.Styles) Option {
	return func(b *Builder) { b.styles = s }
}

func WithLanguages(langs ...app.Language) Option {
	return func(b *Builder) {
		b.target.Languages = append(b.target.Languages, langs...)
	}
}

func WithPrograms(progs ...app.Program) Option {
	return func(b *Builder) {
		b.target.Programs = append(b.target.Programs, progs...)
	}
}

func WithAgents(agents ...app.Agent) Option {
	return func(b *Builder) {
		b.target.Agents = append(b.target.Agents, agents...)
	}
}

func Extends(name string) Option {
	return func(b *Builder) {
		b.target.Extends = name
	}
}

func WithProfile(name string, opts ...Option) Option {
	return func(b *Builder) {
		p, ok := b.profiles[name]
		if !ok {
			p = &Profile{}
			b.profiles[name] = p
		}
		prev := b.target
		b.target = p
		for _, opt := range opts {
			opt(b)
		}
		b.target = prev
	}
}

func New(opts ...Option) *Builder {
	b := &Builder{
		styles:   styles.New(),
		profiles: map[string]*Profile{},
	}
	b.target = &b.base
	for _, opt := range opts {
		opt(b)
	}
	return b
}
