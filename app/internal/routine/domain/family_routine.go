package domain

import (
	"slices"
	"sort"
	"time"

	"github.com/gsousadev/doolar2/internal/shared/domain/entity"
)

type Member struct{ Key, Name string }

// Group é um apelido para vários membros, como "todos" ou "crianças".
type Group struct {
	Key     string
	Members []string
}

// Definition é tudo o que a família personaliza.
type Definition struct {
	Family     string
	Members    []Member
	Groups     []Group
	Blocks     []Block
	Dimensions []Dimension
	Variations []Variation
	Occasions  []Occasion
}

// FamilyRoutine é a raiz do agregado: só existe com uma definição válida.
type FamilyRoutine struct {
	*entity.Entity
	definition Definition
}

func NewFamilyRoutine(def Definition) (*FamilyRoutine, error) {
	return RestoreFamilyRoutine(entity.NewEntity(), def)
}

// RestoreFamilyRoutine remonta uma rotina que já tem identidade.
func RestoreFamilyRoutine(id *entity.Entity, def Definition) (*FamilyRoutine, error) {
	if err := def.validate(); err != nil {
		return nil, err
	}
	return &FamilyRoutine{Entity: id, definition: def}, nil
}

func (r *FamilyRoutine) Definition() Definition { return r.definition }

func (r *FamilyRoutine) Redefine(def Definition) error {
	if err := def.validate(); err != nil {
		return err
	}
	r.definition = def
	return nil
}

// Day é a rotina montada para uma data.
type Day struct {
	Date      time.Time
	Modes     Modes
	Occasions []Occasion
	Blocks    []DayBlock
}

// DayBlock traz o plano que venceu e a variação de onde ele veio. Participants já vem com os grupos abertos.
type DayBlock struct {
	Block     Block
	Variation string
	Plan      BlockPlan
}

// DayOn monta o dia. As dimensões que não vêm em chosen usam o padrão da data.
func (r *FamilyRoutine) DayOn(date time.Time, chosen Modes) (Day, error) {
	def := r.definition
	if err := validateModes(chosen, def.Dimensions); err != nil {
		return Day{}, err
	}
	date = Date(date.Date())
	modes := Modes{}
	for _, d := range def.Dimensions {
		modes[d.Key] = d.defaultOn(date)
		if option, ok := chosen[d.Key]; ok {
			modes[d.Key] = option
		}
	}

	day := Day{Date: date, Modes: modes}
	for _, o := range def.Occasions {
		if o.When.Matches(date, modes) {
			day.Occasions = append(day.Occasions, o)
		}
	}
	sort.SliceStable(day.Occasions, func(i, j int) bool { return day.Occasions[i].Priority > day.Occasions[j].Priority })

	winners := map[string]DayBlock{}
	priority := map[string]int{}
	for _, v := range def.Variations {
		if !v.When.Matches(date, modes) {
			continue
		}
		for _, p := range v.Plans {
			if _, taken := winners[p.Block]; taken && v.Priority < priority[p.Block] {
				continue
			}
			winners[p.Block] = DayBlock{Variation: v.Key, Plan: p}
			priority[p.Block] = v.Priority
		}
	}
	for _, b := range def.Blocks {
		won := winners[b.Key]
		won.Block = b
		won.Plan.Block = b.Key
		won.Plan.Activities = slices.Clone(won.Plan.Activities)
		for i := range won.Plan.Activities {
			a := &won.Plan.Activities[i]
			a.Participants = def.expand(a.Participants)
		}
		day.Blocks = append(day.Blocks, won)
	}
	return day, nil
}

// expand abre os grupos e devolve os membros sem repetição, na ordem da família.
func (d Definition) expand(refs []string) []string {
	in := map[string]bool{}
	for _, ref := range refs {
		in[ref] = true
		for _, g := range d.Groups {
			if g.Key == ref {
				for _, m := range g.Members {
					in[m] = true
				}
			}
		}
	}
	var out []string
	for _, m := range d.Members {
		if in[m.Key] {
			out = append(out, m.Key)
		}
	}
	return out
}

func (d Definition) validate() error {
	if d.Family == "" {
		return invalid("família sem nome")
	}
	if len(d.Members) == 0 || len(d.Blocks) == 0 {
		return invalid("a família precisa de membros e de blocos do dia")
	}
	people, refs := map[string]bool{}, map[string]bool{}
	for _, m := range d.Members {
		if m.Key == "" || m.Name == "" || refs[m.Key] {
			return invalid("membro %q vazio ou repetido", m.Key)
		}
		people[m.Key], refs[m.Key] = true, true
	}
	for _, g := range d.Groups {
		if g.Key == "" || refs[g.Key] || len(g.Members) == 0 {
			return invalid("grupo %q vazio ou repetido", g.Key)
		}
		for _, m := range g.Members {
			if !people[m] {
				return invalid("grupo %q: membro %q não existe", g.Key, m)
			}
		}
		refs[g.Key] = true
	}
	blocks := map[string]Block{}
	for i, b := range d.Blocks {
		if _, dup := blocks[b.Key]; dup || b.Key == "" || b.Name == "" {
			return invalid("bloco %q vazio ou repetido", b.Key)
		}
		if b.Start < 0 || b.End > EndOfDay || b.End <= b.Start || i > 0 && b.Start < d.Blocks[i-1].End {
			return invalid("bloco %q fora de ordem ou sobreposto", b.Key)
		}
		blocks[b.Key] = b
	}
	dimensions := map[string]bool{}
	for _, dim := range d.Dimensions {
		if err := dim.validate(); err != nil {
			return err
		}
		if dimensions[dim.Key] {
			return invalid("dimensão %q repetida", dim.Key)
		}
		dimensions[dim.Key] = true
	}
	variations := map[string]bool{}
	for _, v := range d.Variations {
		if v.Key == "" || variations[v.Key] {
			return invalid("variação %q vazia ou repetida", v.Key)
		}
		variations[v.Key] = true
		if err := v.When.validate(d.Dimensions); err != nil {
			return wrap("variação", v.Key, err)
		}
		planned := map[string]bool{}
		for _, p := range v.Plans {
			b, ok := blocks[p.Block]
			if !ok || planned[p.Block] {
				return invalid("variação %q: bloco %q não existe ou se repete", v.Key, p.Block)
			}
			planned[p.Block] = true
			if err := d.validatePlan(p, b, people, refs); err != nil {
				return wrap("variação", v.Key, err)
			}
		}
	}
	occasions := map[string]bool{}
	for _, o := range d.Occasions {
		if o.Key == "" || o.Title == "" || occasions[o.Key] {
			return invalid("dia especial %q vazio ou repetido", o.Key)
		}
		occasions[o.Key] = true
		if err := o.When.validate(d.Dimensions); err != nil {
			return wrap("dia especial", o.Key, err)
		}
	}
	return nil
}

func (d Definition) validatePlan(p BlockPlan, b Block, people, refs map[string]bool) error {
	if len(p.Cards) > 0 && len(p.Activities) > 0 {
		return invalid("bloco %q mistura cartões e atividades com horário", b.Key)
	}
	for _, c := range slices.Concat(p.Cards, p.Ideas) {
		if c.Title == "" || !people[c.Member] {
			return invalid("cartão %q sem título ou com membro %q inexistente", c.Title, c.Member)
		}
	}
	busy := map[string][]Activity{}
	for _, a := range p.Activities {
		if a.Title == "" || len(a.Participants) == 0 {
			return invalid("atividade das %s sem título ou participante", a.Start)
		}
		if a.Start < 0 || a.End > EndOfDay || a.End <= a.Start {
			return invalid("%q termina antes de começar", a.Title)
		}
		if a.End <= b.Start || a.Start >= b.End {
			return invalid("%q fica fora do bloco %q", a.Title, b.Key)
		}
		for _, ref := range a.Participants {
			if !refs[ref] {
				return invalid("%q: participante %q não existe", a.Title, ref)
			}
		}
		for _, m := range d.expand(a.Participants) {
			for _, other := range busy[m] {
				if a.Start < other.End && other.Start < a.End {
					return invalid("%q e %q ocupam %q ao mesmo tempo, às %s", other.Title, a.Title, m, max(a.Start, other.Start))
				}
			}
			busy[m] = append(busy[m], a)
		}
	}
	return nil
}
