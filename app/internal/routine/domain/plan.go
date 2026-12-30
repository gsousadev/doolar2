package domain

// Block é uma parte do dia: manhã, tarde, noite.
type Block struct {
	Key   string
	Name  string
	Start TimeOfDay
	End   TimeOfDay
}

// Activity tem horário. Participants aceita membros e grupos.
type Activity struct {
	Participants []string
	Start        TimeOfDay
	End          TimeOfDay
	Title        string
	Detail       string
	Illustration string
	Highlighted  bool // aparece no resumo do dia da família
}

// Card é um item sem horário: um passo de uma manhã livre ou uma ideia para a tarde.
type Card struct {
	Member       string
	Title        string
	Detail       string
	Illustration string
}

// BlockPlan é o conteúdo de um bloco: atividades com horário, com ideias opcionais, ou só cartões.
// A atividade que atravessa blocos aparece em cada um deles, para que trocar um bloco não afete o outro.
type BlockPlan struct {
	Block      string
	Activities []Activity
	Ideas      []Card
	Cards      []Card
}

// Variation troca blocos inteiros do dia quando a condição vale. A semana-base também é feita de variações,
// com prioridade menor. Para cada bloco vence a de maior prioridade; no empate, a que vem depois na lista.
type Variation struct {
	Key      string
	When     Condition
	Priority int
	Plans    []BlockPlan
}

// Occasion marca um dia especial no calendário. As trocas de bloco dele, se houver, são variações.
type Occasion struct {
	Key          string
	Title        string
	Detail       string
	Illustration string
	When         Condition
	Priority     int // a maior aparece primeiro
}
