package domain

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalid marca toda violação de regra do domínio.
	ErrInvalid  = errors.New("rotina inválida")
	ErrNotFound = errors.New("rotina não encontrada")
)

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

func wrap(kind, key string, err error) error { return fmt.Errorf("%s %q: %w", kind, key, err) }
