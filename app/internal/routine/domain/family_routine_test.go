package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func at(s string) TimeOfDay {
	t, err := ParseTimeOfDay(s)
	if err != nil {
		panic(err)
	}
	return t
}

func activity(who, start, end, title string) Activity {
	return Activity{Participants: []string{who}, Start: at(start), End: at(end), Title: title}
}

func plan(block string, activities ...Activity) BlockPlan {
	return BlockPlan{Block: block, Activities: activities}
}

// família fictícia
func definition() Definition {
	classes := Date(2027, time.February, 1)
	return Definition{
		Family:  "Família Exemplo",
		Members: []Member{{"ana", "Ana"}, {"bia", "Bia"}, {"caio", "Caio"}},
		Groups:  []Group{{"todos", []string{"ana", "bia", "caio"}}, {"filhos", []string{"caio", "bia"}}},
		Blocks: []Block{
			{"manha", "Manhã", at("05:00"), at("12:00")},
			{"noite", "Noite", at("18:00"), at("24:00")},
		},
		Dimensions: []Dimension{
			{Key: "escola", Name: "Escola", Options: []Option{{"ferias", "Férias"}, {"aulas", "Aulas"}}, Default: "ferias",
				Changes: []DefaultChange{{classes, "aulas"}}},
			{Key: "ritmo", Name: "Ritmo", Options: []Option{{"normal", "Normal"}, {"leve", "Leve"}}, Default: "normal"},
		},
		Variations: []Variation{
			{Key: "base", Plans: []BlockPlan{
				plan("manha", activity("todos", "08:00", "08:30", "Café")),
				plan("noite", activity("filhos", "20:00", "24:00", "Dormir")),
			}},
			{Key: "aulas", Priority: 10, When: Condition{Modes: Modes{"escola": "aulas"}}, Plans: []BlockPlan{
				plan("manha", activity("filhos", "07:00", "12:00", "Escola")),
			}},
			{Key: "canto", Priority: 90, When: Condition{Monthly: &MonthlyRule{time.Sunday, 4, []int{0}}}, Plans: []BlockPlan{
				plan("manha", activity("ana", "08:00", "10:00", "Cantar")),
			}},
		},
		Occasions: []Occasion{
			{Key: "domingo", Title: "Domingo", Priority: 1, When: Condition{Weekdays: []time.Weekday{time.Sunday}}},
			{Key: "canto", Title: "Canto", Priority: 2, When: Condition{Monthly: &MonthlyRule{time.Sunday, 4, []int{0}}}},
		},
	}
}

func dayOn(t *testing.T, date time.Time, modes Modes) Day {
	t.Helper()
	r, err := NewFamilyRoutine(definition())
	require.NoError(t, err)
	day, err := r.DayOn(date, modes)
	require.NoError(t, err)
	return day
}

func TestDayOn_ExpandsGroupsInFamilyOrder(t *testing.T) {
	day := dayOn(t, Date(2027, 1, 5), nil)
	assert.Equal(t, []string{"ana", "bia", "caio"}, day.Blocks[0].Plan.Activities[0].Participants)
	assert.Equal(t, []string{"bia", "caio"}, day.Blocks[1].Plan.Activities[0].Participants)
}

func TestDayOn_DefaultModeChangesByDateAndChoiceWins(t *testing.T) {
	assert.Equal(t, "base", dayOn(t, Date(2027, 1, 31), nil).Blocks[0].Variation)
	assert.Equal(t, "aulas", dayOn(t, Date(2027, 2, 1), nil).Blocks[0].Variation)
	assert.Equal(t, "base", dayOn(t, Date(2027, 2, 1), Modes{"escola": "ferias"}).Blocks[0].Variation)
}

func TestDayOn_VariationReplacesOnlyItsBlocks(t *testing.T) {
	day := dayOn(t, Date(2027, 2, 28), nil) // quarto domingo, com aulas
	assert.Equal(t, "canto", day.Blocks[0].Variation)
	assert.Equal(t, "base", day.Blocks[1].Variation)
	require.Len(t, day.Occasions, 2)
	assert.Equal(t, "canto", day.Occasions[0].Key)
}

func TestDayOn_UnknownModeIsRejected(t *testing.T) {
	r, err := NewFamilyRoutine(definition())
	require.NoError(t, err)
	_, err = r.DayOn(Date(2027, 1, 5), Modes{"escola": "greve"})
	assert.ErrorIs(t, err, ErrInvalid)
}

func TestMonthlyRule_CrossesMonths(t *testing.T) {
	// primeiro sábado de maio de 2027 é dia 1º; a véspera cai em abril
	eve := Condition{Monthly: &MonthlyRule{time.Saturday, 1, []int{1}}}
	assert.True(t, eve.Matches(Date(2027, 4, 30), nil))
	after := Condition{Monthly: &MonthlyRule{time.Saturday, 1, []int{-1}}}
	assert.True(t, after.Matches(Date(2027, 5, 2), nil))
	assert.False(t, after.Matches(Date(2027, 5, 1), nil))
}

func TestCondition_PeriodIsInclusive(t *testing.T) {
	from, until := Date(2027, 1, 18), Date(2027, 1, 20)
	c := Condition{From: &from, Until: &until}
	assert.False(t, c.Matches(Date(2027, 1, 17), nil))
	assert.True(t, c.Matches(from, nil))
	assert.True(t, c.Matches(until, nil))
	assert.False(t, c.Matches(Date(2027, 1, 21), nil))
}

func TestNewFamilyRoutine_RejectsInvalidDefinitions(t *testing.T) {
	morning := func(d *Definition, a ...Activity) { d.Variations[0].Plans[0].Activities = a }
	cases := map[string]func(*Definition){
		"mesma pessoa em dois lugares": func(d *Definition) {
			morning(d, activity("todos", "08:00", "09:00", "Café"), activity("bia", "08:30", "10:00", "Aula"))
		},
		"horário invertido":         func(d *Definition) { morning(d, activity("ana", "09:00", "08:00", "Café")) },
		"fora do bloco":             func(d *Definition) { morning(d, activity("ana", "13:00", "14:00", "Café")) },
		"participante desconhecido": func(d *Definition) { morning(d, activity("zeca", "08:00", "09:00", "Café")) },
		"modo desconhecido":         func(d *Definition) { d.Variations[1].When.Modes = Modes{"escola": "greve"} },
		"blocos sobrepostos":        func(d *Definition) { d.Blocks[1].Start = at("11:00") },
		"variação repetida":         func(d *Definition) { d.Variations[1].Key = "base" },
		"sem membros":               func(d *Definition) { d.Members = nil },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			def := definition()
			change(&def)
			_, err := NewFamilyRoutine(def)
			assert.ErrorIs(t, err, ErrInvalid)
		})
	}
}

func TestParseTimeOfDay(t *testing.T) {
	assert.Equal(t, "24:00", at("24:00").String())
	for _, s := range []string{"8:00", "24:01", "10:60", "", "10h00"} {
		_, err := ParseTimeOfDay(s)
		assert.ErrorIs(t, err, ErrInvalid, s)
	}
}
