package application

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/gsousadev/doolar2/internal/routine/domain"
)

type RoutineService struct {
	repository domain.FamilyRoutineRepository
}

func NewRoutineService(repository domain.FamilyRoutineRepository) *RoutineService {
	return &RoutineService{repository: repository}
}

func (s *RoutineService) Create(ctx context.Context, def domain.Definition) (*domain.FamilyRoutine, error) {
	routine, err := domain.NewFamilyRoutine(def)
	if err != nil {
		return nil, err
	}
	return routine, s.repository.Save(ctx, routine)
}

func (s *RoutineService) Get(ctx context.Context, id uuid.UUID) (*domain.FamilyRoutine, error) {
	return s.repository.FindByID(ctx, id)
}

func (s *RoutineService) Redefine(ctx context.Context, id uuid.UUID, def domain.Definition) (*domain.FamilyRoutine, error) {
	routine, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := routine.Redefine(def); err != nil {
		return nil, err
	}
	return routine, s.repository.Save(ctx, routine)
}

func (s *RoutineService) DayOn(ctx context.Context, id uuid.UUID, date time.Time, modes domain.Modes) (domain.Day, error) {
	routine, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return domain.Day{}, err
	}
	return routine.DayOn(date, modes)
}
