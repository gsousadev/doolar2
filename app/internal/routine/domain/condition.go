package domain

import (
	"slices"
	"time"
)

// Modes é a opção ativa de cada dimensão, por exemplo {"escola": "aulas"}.
type Modes map[string]string

// MonthlyRule conta dias a partir do enésimo dia da semana do mês.
// "Uma semana antes do quarto domingo" é {Weekday: Sunday, Ordinal: 4, DaysBefore: [7]};
// valor negativo em DaysBefore cai depois da data de referência.
type MonthlyRule struct {
	Weekday    time.Weekday
	Ordinal    int
	DaysBefore []int
}

func (r MonthlyRule) matches(date time.Time) bool {
	return slices.ContainsFunc(r.DaysBefore, func(n int) bool {
		ref := date.AddDate(0, 0, n)
		return ref.Weekday() == r.Weekday && (ref.Day()-1)/7+1 == r.Ordinal
	})
}

// Condition diz quando algo vale. Campo vazio não restringe; os preenchidos valem juntos.
type Condition struct {
	Weekdays []time.Weekday
	Modes    Modes
	From     *time.Time // inclusive
	Until    *time.Time // inclusive
	Monthly  *MonthlyRule
}

func (c Condition) Matches(date time.Time, active Modes) bool {
	if len(c.Weekdays) > 0 && !slices.Contains(c.Weekdays, date.Weekday()) {
		return false
	}
	for dimension, option := range c.Modes {
		if active[dimension] != option {
			return false
		}
	}
	if c.From != nil && date.Before(*c.From) || c.Until != nil && date.After(*c.Until) {
		return false
	}
	return c.Monthly == nil || c.Monthly.matches(date)
}

func (c Condition) validate(dimensions []Dimension) error {
	for _, w := range c.Weekdays {
		if w < time.Sunday || w > time.Saturday {
			return invalid("dia da semana %d", w)
		}
	}
	if err := validateModes(c.Modes, dimensions); err != nil {
		return err
	}
	if c.From != nil && c.Until != nil && c.Until.Before(*c.From) {
		return invalid("período termina antes de começar")
	}
	if m := c.Monthly; m != nil {
		if m.Weekday < time.Sunday || m.Weekday > time.Saturday || m.Ordinal < 1 || m.Ordinal > 5 || len(m.DaysBefore) == 0 {
			return invalid("regra mensal incompleta")
		}
	}
	return nil
}

// Date devolve o dia civil, sem hora nem fuso, que é como o domínio compara datas.
func Date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
