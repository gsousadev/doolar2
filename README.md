# Doolar

Backend da rotina da família: cada casa define seus membros, blocos do dia, modos (férias ou aulas, ritmo normal ou leve) e dias especiais, e a API monta o dia para qualquer data.

> Repositório público. Não coloque dados reais de família em exemplos, testes, issues ou PRs. Use a [família fictícia](app/examples/familia-exemplo.json).

## Como o dia é montado

`FamilyRoutine` é o agregado. A operação central é `DayOn(data, modos)`:

1. **Modos.** Cada dimensão usa a opção escolhida ou o padrão da data (por exemplo, `aulas` a partir do começo das aulas).
2. **Variações.** Uma variação tem uma condição (dia da semana, modos, período, regra mensal como "segundo sábado"), uma prioridade e planos para um ou mais blocos. A semana-base é uma variação de prioridade menor.
3. **Blocos.** Para cada bloco vence a variação de maior prioridade; no empate, a última da lista. Trocar um bloco não mexe nos outros.
4. **Dias especiais.** Os que valem na data vêm em `occasions`, por prioridade.

Uma rotina só é aceita se for válida: ninguém em dois lugares ao mesmo tempo no mesmo bloco, sem horário invertido, atividade dentro do bloco, participantes e modos existentes.

## Estrutura

```
app/
├── cmd/http              API
├── cmd/cli               varredura da rede local (casa)
├── examples              família fictícia
└── internal
    ├── routine           domain, application, infrastructure/postgres, presentation
    ├── house             pessoas, cômodos e dispositivos
    └── shared
```

## Rodar

```bash
cp .env.example .env   # escolha a senha do banco (só letras e números, porque ela entra na URL)
docker compose up
curl -X POST --data-binary @app/examples/familia-exemplo.json localhost:8080/routines
curl 'localhost:8080/routines/<id>/days/2027-02-13?ritmo=leve'
```

As migrations rodam quando a API sobe. A API **ainda não tem login**: não a exponha na internet.

| Rota | Uso |
|---|---|
| `POST /routines` | cria a rotina de uma família |
| `GET /routines/{id}` | lê a definição |
| `PUT /routines/{id}` | troca a definição inteira |
| `GET /routines/{id}/days/{AAAA-MM-DD}?dimensao=opcao` | monta o dia |
| `GET /health` | API e banco no ar |

Variáveis: `DATABASE_URL` (obrigatória) e `PORT` (padrão 8080).

## Testes

```bash
cd app
go test ./...
TEST_DATABASE_URL="postgres://doolar:$POSTGRES_PASSWORD@localhost:5432/doolar" go test ./...   # inclui o Postgres
```
