package domain

import (
	"context"

	"github.com/google/uuid"
)

type FamilyRoutineRepository interface {
	Save(ctx context.Context, routine *FamilyRoutine) error
	// FindByID devolve ErrNotFound quando a rotina não existe.
	FindByID(ctx context.Context, id uuid.UUID) (*FamilyRoutine, error)
}
