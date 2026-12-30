package domain

import (
	"slices"
	"time"
)

// Dimension é um eixo da rotina que a família liga e desliga, como escola ou ritmo da casa.
type Dimension struct {
	Key     string
	Name    string
	Options []Option
	Default string
	Changes []DefaultChange // trocas do padrão por data, como o começo das aulas
}

type Option struct{ Key, Name string }

type DefaultChange struct {
	From   time.Time
	Option string
}

func (d Dimension) has(option string) bool {
	return slices.ContainsFunc(d.Options, func(o Option) bool { return o.Key == option })
}

func (d Dimension) defaultOn(date time.Time) string {
	option, since := d.Default, time.Time{}
	for _, c := range d.Changes {
		if !c.From.After(date) && !c.From.Before(since) {
			option, since = c.Option, c.From
		}
	}
	return option
}

func (d Dimension) validate() error {
	if d.Key == "" || d.Name == "" {
		return invalid("dimensão sem chave ou nome")
	}
	seen := map[string]bool{}
	for _, o := range d.Options {
		if o.Key == "" || o.Name == "" || seen[o.Key] {
			return invalid("dimensão %q tem opção vazia ou repetida", d.Key)
		}
		seen[o.Key] = true
	}
	if !d.has(d.Default) {
		return invalid("dimensão %q: padrão %q não existe", d.Key, d.Default)
	}
	for _, c := range d.Changes {
		if !d.has(c.Option) {
			return invalid("dimensão %q: opção %q não existe", d.Key, c.Option)
		}
	}
	return nil
}

func validateModes(modes Modes, dimensions []Dimension) error {
	for key, option := range modes {
		i := slices.IndexFunc(dimensions, func(d Dimension) bool { return d.Key == key })
		if i < 0 {
			return invalid("dimensão %q não existe", key)
		}
		if !dimensions[i].has(option) {
			return invalid("dimensão %q não tem a opção %q", key, option)
		}
	}
	return nil
}
