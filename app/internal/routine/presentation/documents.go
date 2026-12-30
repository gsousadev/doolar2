package presentation

import (
	"time"

	"github.com/gsousadev/doolar2/internal/routine/domain"
)

// Os documentos abaixo são o contrato JSON; o domínio não conhece JSON.

type memberDoc struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

type groupDoc struct {
	Key     string   `json:"key"`
	Members []string `json:"members"`
}

type blockDoc struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Start string `json:"start"`
	End   string `json:"end"`
}

type dimensionDoc struct {
	Key     string      `json:"key"`
	Name    string      `json:"name"`
	Default string      `json:"default"`
	Options []memberDoc `json:"options"`
	Changes []changeDoc `json:"changes,omitempty"`
}

type changeDoc struct {
	From   string `json:"from"`
	Option string `json:"option"`
}

type monthlyDoc struct {
	Weekday    int   `json:"weekday"`
	Ordinal    int   `json:"ordinal"`
	DaysBefore []int `json:"days_before"`
}

// conditionDoc: weekday vai de 0 (domingo) a 6 (sábado).
type conditionDoc struct {
	Weekdays []int             `json:"weekdays,omitempty"`
	Modes    map[string]string `json:"modes,omitempty"`
	From     string            `json:"from,omitempty"`
	Until    string            `json:"until,omitempty"`
	Monthly  *monthlyDoc       `json:"monthly,omitempty"`
}

type activityDoc struct {
	Participants []string `json:"participants"`
	Start        string   `json:"start"`
	End          string   `json:"end"`
	Title        string   `json:"title"`
	Detail       string   `json:"detail,omitempty"`
	Illustration string   `json:"illustration,omitempty"`
	Highlighted  bool     `json:"highlighted,omitempty"`
}

type cardDoc struct {
	Member       string `json:"member"`
	Title        string `json:"title"`
	Detail       string `json:"detail,omitempty"`
	Illustration string `json:"illustration,omitempty"`
}

type planDoc struct {
	Block      string        `json:"block"`
	Activities []activityDoc `json:"activities,omitempty"`
	Ideas      []cardDoc     `json:"ideas,omitempty"`
	Cards      []cardDoc     `json:"cards,omitempty"`
}

type variationDoc struct {
	Key      string       `json:"key"`
	Priority int          `json:"priority"`
	When     conditionDoc `json:"when"`
	Plans    []planDoc    `json:"plans"`
}

type occasionDoc struct {
	Key          string        `json:"key"`
	Title        string        `json:"title"`
	Detail       string        `json:"detail,omitempty"`
	Illustration string        `json:"illustration,omitempty"`
	Priority     int           `json:"priority"`
	When         *conditionDoc `json:"when,omitempty"`
}

type routineDoc struct {
	ID         string         `json:"id,omitempty"`
	Family     string         `json:"family"`
	Members    []memberDoc    `json:"members"`
	Groups     []groupDoc     `json:"groups"`
	Blocks     []blockDoc     `json:"blocks"`
	Dimensions []dimensionDoc `json:"dimensions"`
	Variations []variationDoc `json:"variations"`
	Occasions  []occasionDoc  `json:"occasions"`
}

type dayBlockDoc struct {
	blockDoc
	Variation  string        `json:"variation,omitempty"`
	Activities []activityDoc `json:"activities"`
	Ideas      []cardDoc     `json:"ideas,omitempty"`
	Cards      []cardDoc     `json:"cards,omitempty"`
}

type dayDoc struct {
	Date      string            `json:"date"`
	Weekday   int               `json:"weekday"`
	Modes     map[string]string `json:"modes"`
	Occasions []occasionDoc     `json:"occasions"`
	Blocks    []dayBlockDoc     `json:"blocks"`
}

// each nunca devolve nil, para o JSON sair [] e não null.
func each[A, B any](in []A, f func(A) B) []B {
	out := make([]B, 0, len(in))
	for _, a := range in {
		out = append(out, f(a))
	}
	return out
}

// ---- domínio para documento

func routineToDoc(r *domain.FamilyRoutine) routineDoc {
	d := r.Definition()
	return routineDoc{
		ID:      r.ID.String(),
		Family:  d.Family,
		Members: each(d.Members, func(m domain.Member) memberDoc { return memberDoc(m) }),
		Groups:  each(d.Groups, func(g domain.Group) groupDoc { return groupDoc(g) }),
		Blocks:  each(d.Blocks, blockToDoc),
		Dimensions: each(d.Dimensions, func(x domain.Dimension) dimensionDoc {
			return dimensionDoc{x.Key, x.Name, x.Default,
				each(x.Options, func(o domain.Option) memberDoc { return memberDoc(o) }),
				each(x.Changes, func(c domain.DefaultChange) changeDoc { return changeDoc{c.From.Format(time.DateOnly), c.Option} })}
		}),
		Variations: each(d.Variations, func(v domain.Variation) variationDoc {
			return variationDoc{v.Key, v.Priority, conditionToDoc(v.When), each(v.Plans, func(p domain.BlockPlan) planDoc {
				return planDoc{p.Block, each(p.Activities, activityToDoc), each(p.Ideas, cardToDoc), each(p.Cards, cardToDoc)}
			})}
		}),
		Occasions: each(d.Occasions, func(o domain.Occasion) occasionDoc {
			doc, when := occasionToDoc(o), conditionToDoc(o.When)
			doc.When = &when
			return doc
		}),
	}
}

func dayToDoc(d domain.Day) dayDoc {
	return dayDoc{
		Date:      d.Date.Format(time.DateOnly),
		Weekday:   int(d.Date.Weekday()),
		Modes:     d.Modes,
		Occasions: each(d.Occasions, occasionToDoc),
		Blocks: each(d.Blocks, func(b domain.DayBlock) dayBlockDoc {
			return dayBlockDoc{blockToDoc(b.Block), b.Variation,
				each(b.Plan.Activities, activityToDoc), each(b.Plan.Ideas, cardToDoc), each(b.Plan.Cards, cardToDoc)}
		}),
	}
}

func blockToDoc(b domain.Block) blockDoc {
	return blockDoc{b.Key, b.Name, b.Start.String(), b.End.String()}
}

func activityToDoc(a domain.Activity) activityDoc {
	return activityDoc{a.Participants, a.Start.String(), a.End.String(), a.Title, a.Detail, a.Illustration, a.Highlighted}
}

func cardToDoc(c domain.Card) cardDoc { return cardDoc(c) }

func occasionToDoc(o domain.Occasion) occasionDoc {
	return occasionDoc{Key: o.Key, Title: o.Title, Detail: o.Detail, Illustration: o.Illustration, Priority: o.Priority}
}

func conditionToDoc(c domain.Condition) conditionDoc {
	doc := conditionDoc{Modes: c.Modes, Weekdays: each(c.Weekdays, func(w time.Weekday) int { return int(w) })}
	if c.From != nil {
		doc.From = c.From.Format(time.DateOnly)
	}
	if c.Until != nil {
		doc.Until = c.Until.Format(time.DateOnly)
	}
	if m := c.Monthly; m != nil {
		doc.Monthly = &monthlyDoc{int(m.Weekday), m.Ordinal, m.DaysBefore}
	}
	return doc
}

// ---- documento para domínio

// reader guarda o primeiro erro de formato, para a conversão não parar a cada campo.
type reader struct{ err error }

func (r *reader) clock(s string) domain.TimeOfDay {
	t, err := domain.ParseTimeOfDay(s)
	if err != nil && r.err == nil {
		r.err = err
	}
	return t
}

func (r *reader) date(s string) time.Time {
	t, err := parseDate(s)
	if err != nil && r.err == nil {
		r.err = err
	}
	return t
}

func (r *reader) optionalDate(s string) *time.Time {
	if s == "" {
		return nil
	}
	t := r.date(s)
	return &t
}

func (r *reader) condition(d conditionDoc) domain.Condition {
	c := domain.Condition{Modes: d.Modes, From: r.optionalDate(d.From), Until: r.optionalDate(d.Until),
		Weekdays: each(d.Weekdays, func(w int) time.Weekday { return time.Weekday(w) })}
	if m := d.Monthly; m != nil {
		c.Monthly = &domain.MonthlyRule{Weekday: time.Weekday(m.Weekday), Ordinal: m.Ordinal, DaysBefore: m.DaysBefore}
	}
	return c
}

func (d routineDoc) definition() (domain.Definition, error) {
	r := &reader{}
	card := func(c cardDoc) domain.Card { return domain.Card(c) }
	def := domain.Definition{
		Family:  d.Family,
		Members: each(d.Members, func(m memberDoc) domain.Member { return domain.Member(m) }),
		Groups:  each(d.Groups, func(g groupDoc) domain.Group { return domain.Group(g) }),
		Blocks: each(d.Blocks, func(b blockDoc) domain.Block {
			return domain.Block{Key: b.Key, Name: b.Name, Start: r.clock(b.Start), End: r.clock(b.End)}
		}),
		Dimensions: each(d.Dimensions, func(x dimensionDoc) domain.Dimension {
			return domain.Dimension{Key: x.Key, Name: x.Name, Default: x.Default,
				Options: each(x.Options, func(o memberDoc) domain.Option { return domain.Option(o) }),
				Changes: each(x.Changes, func(c changeDoc) domain.DefaultChange {
					return domain.DefaultChange{From: r.date(c.From), Option: c.Option}
				})}
		}),
		Variations: each(d.Variations, func(v variationDoc) domain.Variation {
			return domain.Variation{Key: v.Key, Priority: v.Priority, When: r.condition(v.When),
				Plans: each(v.Plans, func(p planDoc) domain.BlockPlan {
					return domain.BlockPlan{Block: p.Block, Ideas: each(p.Ideas, card), Cards: each(p.Cards, card),
						Activities: each(p.Activities, func(a activityDoc) domain.Activity {
							return domain.Activity{Participants: a.Participants, Start: r.clock(a.Start), End: r.clock(a.End),
								Title: a.Title, Detail: a.Detail, Illustration: a.Illustration, Highlighted: a.Highlighted}
						})}
				})}
		}),
		Occasions: each(d.Occasions, func(o occasionDoc) domain.Occasion {
			out := domain.Occasion{Key: o.Key, Title: o.Title, Detail: o.Detail, Illustration: o.Illustration, Priority: o.Priority}
			if o.When != nil {
				out.When = r.condition(*o.When)
			}
			return out
		}),
	}
	return def, r.err
}
