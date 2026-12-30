package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/gsousadev/doolar2/internal/routine/domain"
	"github.com/gsousadev/doolar2/internal/shared/domain/entity"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FamilyRoutineRepository struct{ pool *pgxpool.Pool }

var _ domain.FamilyRoutineRepository = (*FamilyRoutineRepository)(nil)

func NewFamilyRoutineRepository(pool *pgxpool.Pool) *FamilyRoutineRepository {
	return &FamilyRoutineRepository{pool: pool}
}

const conditionColumns = `weekdays, modes, valid_from, valid_until, monthly_weekday, monthly_ordinal, monthly_days_before`

// Save grava o agregado inteiro: troca todas as partes dentro de uma transação.
func (r *FamilyRoutineRepository) Save(ctx context.Context, routine *domain.FamilyRoutine) error {
	id, def := routine.ID, routine.Definition()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO family_routines (id, family) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET family = excluded.family, updated_at = now()`, id, def.Family)
	// variações antes de blocos e dimensões; os planos, itens e opções saem em cascata
	for _, table := range []string{"routine_variations", "routine_occasions", "routine_dimensions", "routine_blocks", "routine_groups", "routine_members"} {
		b.Queue(`DELETE FROM `+table+` WHERE routine_id = $1`, id)
	}
	for i, m := range def.Members {
		b.Queue(`INSERT INTO routine_members (routine_id, key, position, name) VALUES ($1, $2, $3, $4)`, id, m.Key, i, m.Name)
	}
	for i, g := range def.Groups {
		b.Queue(`INSERT INTO routine_groups (routine_id, key, position, members) VALUES ($1, $2, $3, $4)`, id, g.Key, i, g.Members)
	}
	for i, k := range def.Blocks {
		b.Queue(`INSERT INTO routine_blocks (routine_id, key, position, name, start_minute, end_minute) VALUES ($1, $2, $3, $4, $5, $6)`,
			id, k.Key, i, k.Name, int(k.Start), int(k.End))
	}
	for i, d := range def.Dimensions {
		b.Queue(`INSERT INTO routine_dimensions (routine_id, key, position, name, default_option) VALUES ($1, $2, $3, $4, $5)`, id, d.Key, i, d.Name, d.Default)
		for j, o := range d.Options {
			b.Queue(`INSERT INTO routine_dimension_options (routine_id, dimension_key, key, position, name) VALUES ($1, $2, $3, $4, $5)`, id, d.Key, o.Key, j, o.Name)
		}
		for j, c := range d.Changes {
			b.Queue(`INSERT INTO routine_dimension_changes (routine_id, dimension_key, position, from_date, option_key) VALUES ($1, $2, $3, $4, $5)`, id, d.Key, j, c.From, c.Option)
		}
	}
	for i, v := range def.Variations {
		b.Queue(`INSERT INTO routine_variations (routine_id, key, position, priority, `+conditionColumns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`, append([]any{id, v.Key, i, v.Priority}, conditionArgs(v.When)...)...)
		for j, p := range v.Plans {
			b.Queue(`INSERT INTO routine_block_plans (routine_id, variation_key, block_key, position) VALUES ($1, $2, $3, $4)`, id, v.Key, p.Block, j)
			item := func(kind string, position int, who []string, start, end *int, title, detail, illustration string, highlighted bool) {
				b.Queue(`INSERT INTO routine_plan_items (routine_id, variation_key, block_key, kind, position, participants, start_minute, end_minute, title, detail, illustration, highlighted)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
					id, v.Key, p.Block, kind, position, who, start, end, title, detail, illustration, highlighted)
			}
			for n, a := range p.Activities {
				start, end := int(a.Start), int(a.End)
				item("activity", n, a.Participants, &start, &end, a.Title, a.Detail, a.Illustration, a.Highlighted)
			}
			for n, c := range p.Ideas {
				item("idea", n, []string{c.Member}, nil, nil, c.Title, c.Detail, c.Illustration, false)
			}
			for n, c := range p.Cards {
				item("card", n, []string{c.Member}, nil, nil, c.Title, c.Detail, c.Illustration, false)
			}
		}
	}
	for i, o := range def.Occasions {
		b.Queue(`INSERT INTO routine_occasions (routine_id, key, position, priority, title, detail, illustration, `+conditionColumns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
			append([]any{id, o.Key, i, o.Priority, o.Title, o.Detail, o.Illustration}, conditionArgs(o.When)...)...)
	}
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

func (r *FamilyRoutineRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.FamilyRoutine, error) {
	var def domain.Definition
	// uma foto única do banco: sem isso, um Save no meio da leitura misturaria duas versões
	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT family FROM family_routines WHERE id = $1`, id).Scan(&def.Family)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		return load(ctx, tx, id, &def)
	})
	if err != nil {
		return nil, err
	}
	return domain.RestoreFamilyRoutine(&entity.Entity{ID: id}, def)
}

func load(ctx context.Context, tx pgx.Tx, id uuid.UUID, def *domain.Definition) error {
	each := func(sql string, scan func(row pgx.Rows) error) error {
		rows, err := tx.Query(ctx, sql, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if err := scan(rows); err != nil {
				return err
			}
		}
		return rows.Err()
	}

	dimensions, plans := map[string]int{}, map[[2]string]*domain.BlockPlan{}
	variations := map[string]int{}
	steps := []struct {
		sql  string
		scan func(pgx.Rows) error
	}{
		{`SELECT key, name FROM routine_members WHERE routine_id = $1 ORDER BY position`, func(row pgx.Rows) error {
			var m domain.Member
			err := row.Scan(&m.Key, &m.Name)
			def.Members = append(def.Members, m)
			return err
		}},
		{`SELECT key, members FROM routine_groups WHERE routine_id = $1 ORDER BY position`, func(row pgx.Rows) error {
			var g domain.Group
			err := row.Scan(&g.Key, &g.Members)
			def.Groups = append(def.Groups, g)
			return err
		}},
		{`SELECT key, name, start_minute, end_minute FROM routine_blocks WHERE routine_id = $1 ORDER BY position`, func(row pgx.Rows) error {
			var b domain.Block
			err := row.Scan(&b.Key, &b.Name, &b.Start, &b.End)
			def.Blocks = append(def.Blocks, b)
			return err
		}},
		{`SELECT key, name, default_option FROM routine_dimensions WHERE routine_id = $1 ORDER BY position`, func(row pgx.Rows) error {
			var d domain.Dimension
			err := row.Scan(&d.Key, &d.Name, &d.Default)
			dimensions[d.Key] = len(def.Dimensions)
			def.Dimensions = append(def.Dimensions, d)
			return err
		}},
		{`SELECT dimension_key, key, name FROM routine_dimension_options WHERE routine_id = $1 ORDER BY dimension_key, position`, func(row pgx.Rows) error {
			var key string
			var o domain.Option
			err := row.Scan(&key, &o.Key, &o.Name)
			d := &def.Dimensions[dimensions[key]]
			d.Options = append(d.Options, o)
			return err
		}},
		{`SELECT dimension_key, from_date, option_key FROM routine_dimension_changes WHERE routine_id = $1 ORDER BY dimension_key, position`, func(row pgx.Rows) error {
			var key string
			var c domain.DefaultChange
			err := row.Scan(&key, &c.From, &c.Option)
			d := &def.Dimensions[dimensions[key]]
			d.Changes = append(d.Changes, c)
			return err
		}},
		{`SELECT key, priority, ` + conditionColumns + ` FROM routine_variations WHERE routine_id = $1 ORDER BY position`, func(row pgx.Rows) error {
			var v domain.Variation
			var c conditionRow
			err := row.Scan(append([]any{&v.Key, &v.Priority}, c.targets()...)...)
			v.When = c.condition()
			variations[v.Key] = len(def.Variations)
			def.Variations = append(def.Variations, v)
			return err
		}},
		{`SELECT variation_key, block_key FROM routine_block_plans WHERE routine_id = $1 ORDER BY variation_key, position`, func(row pgx.Rows) error {
			var variation string
			var p domain.BlockPlan
			err := row.Scan(&variation, &p.Block)
			v := &def.Variations[variations[variation]]
			v.Plans = append(v.Plans, p)
			return err
		}},
	}
	for _, s := range steps {
		if err := each(s.sql, s.scan); err != nil {
			return err
		}
	}
	for i := range def.Variations {
		v := &def.Variations[i]
		for j := range v.Plans {
			plans[[2]string{v.Key, v.Plans[j].Block}] = &v.Plans[j]
		}
	}
	err := each(`SELECT variation_key, block_key, kind, participants, coalesce(start_minute, 0), coalesce(end_minute, 0), title, detail, illustration, highlighted
		FROM routine_plan_items WHERE routine_id = $1 ORDER BY variation_key, block_key, kind, position`, func(row pgx.Rows) error {
		var variation, block, kind string
		var a domain.Activity
		if err := row.Scan(&variation, &block, &kind, &a.Participants, &a.Start, &a.End, &a.Title, &a.Detail, &a.Illustration, &a.Highlighted); err != nil {
			return err
		}
		p := plans[[2]string{variation, block}]
		if kind == "activity" {
			p.Activities = append(p.Activities, a)
			return nil
		}
		card := domain.Card{Member: a.Participants[0], Title: a.Title, Detail: a.Detail, Illustration: a.Illustration}
		if kind == "idea" {
			p.Ideas = append(p.Ideas, card)
		} else {
			p.Cards = append(p.Cards, card)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return each(`SELECT key, priority, title, detail, illustration, `+conditionColumns+` FROM routine_occasions WHERE routine_id = $1 ORDER BY position`, func(row pgx.Rows) error {
		var o domain.Occasion
		var c conditionRow
		err := row.Scan(append([]any{&o.Key, &o.Priority, &o.Title, &o.Detail, &o.Illustration}, c.targets()...)...)
		o.When = c.condition()
		def.Occasions = append(def.Occasions, o)
		return err
	})
}

type conditionRow struct {
	weekdays         []int
	modes            domain.Modes
	from, until      *time.Time
	weekday, ordinal *int
	daysBefore       []int
}

func conditionArgs(c domain.Condition) []any {
	row := conditionRow{modes: c.Modes, from: c.From, until: c.Until}
	for _, w := range c.Weekdays {
		row.weekdays = append(row.weekdays, int(w))
	}
	if m := c.Monthly; m != nil {
		weekday := int(m.Weekday)
		row.weekday, row.ordinal, row.daysBefore = &weekday, &m.Ordinal, m.DaysBefore
	}
	return []any{row.weekdays, row.modes, row.from, row.until, row.weekday, row.ordinal, row.daysBefore}
}

func (r *conditionRow) targets() []any {
	return []any{&r.weekdays, &r.modes, &r.from, &r.until, &r.weekday, &r.ordinal, &r.daysBefore}
}

func (r *conditionRow) condition() domain.Condition {
	c := domain.Condition{Modes: r.modes, From: r.from, Until: r.until}
	for _, w := range r.weekdays {
		c.Weekdays = append(c.Weekdays, time.Weekday(w))
	}
	if r.weekday != nil && r.ordinal != nil {
		c.Monthly = &domain.MonthlyRule{Weekday: time.Weekday(*r.weekday), Ordinal: *r.ordinal, DaysBefore: r.daysBefore}
	}
	return c
}
