package presentation

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gsousadev/doolar2/internal/routine/application"
	"github.com/gsousadev/doolar2/internal/routine/domain"
	"github.com/gsousadev/doolar2/internal/shared/presentation"
)

const maxBody = 4 << 20

type RoutineHandler struct{ service *application.RoutineService }

func NewRoutineHandler(service *application.RoutineService) *RoutineHandler {
	return &RoutineHandler{service: service}
}

func (h *RoutineHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /routines", h.create)
	mux.HandleFunc("GET /routines/{id}", h.get)
	mux.HandleFunc("PUT /routines/{id}", h.redefine)
	mux.HandleFunc("GET /routines/{id}/days/{date}", h.day)
}

func (h *RoutineHandler) create(w http.ResponseWriter, r *http.Request) {
	def, err := readDefinition(w, r)
	if err != nil {
		respondError(w, err)
		return
	}
	routine, err := h.service.Create(r.Context(), def)
	if err != nil {
		respondError(w, err)
		return
	}
	w.Header().Set("Location", "/routines/"+routine.ID.String())
	presentation.RespondSuccess(w, http.StatusCreated, "Rotina criada", routineToDoc(routine))
}

func (h *RoutineHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		respondError(w, err)
		return
	}
	routine, err := h.service.Get(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	presentation.RespondSuccess(w, http.StatusOK, "Rotina", routineToDoc(routine))
}

func (h *RoutineHandler) redefine(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		respondError(w, err)
		return
	}
	def, err := readDefinition(w, r)
	if err != nil {
		respondError(w, err)
		return
	}
	routine, err := h.service.Redefine(r.Context(), id, def)
	if err != nil {
		respondError(w, err)
		return
	}
	presentation.RespondSuccess(w, http.StatusOK, "Rotina atualizada", routineToDoc(routine))
}

// day monta o dia. Cada parâmetro da query escolhe a opção de uma dimensão: ?escola=aulas&ritmo=leve
func (h *RoutineHandler) day(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		respondError(w, err)
		return
	}
	date, err := parseDate(r.PathValue("date"))
	if err != nil {
		respondError(w, err)
		return
	}
	modes := domain.Modes{}
	for dimension := range r.URL.Query() {
		modes[dimension] = r.URL.Query().Get(dimension)
	}
	day, err := h.service.DayOn(r.Context(), id, date, modes)
	if err != nil {
		respondError(w, err)
		return
	}
	presentation.RespondSuccess(w, http.StatusOK, "Dia", dayToDoc(day))
}

func readDefinition(w http.ResponseWriter, r *http.Request) (domain.Definition, error) {
	var doc routineDoc
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&doc); err != nil {
		return domain.Definition{}, fmt.Errorf("%w: %w", errBadRequest, err)
	}
	return doc.definition()
}

var errBadRequest = errors.New("requisição inválida")

func pathID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return id, fmt.Errorf("%w: id", errBadRequest)
	}
	return id, nil
}

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return t, fmt.Errorf("%w: data %q, use AAAA-MM-DD", errBadRequest, s)
	}
	return t, nil
}

func respondError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errBadRequest):
		presentation.RespondError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrInvalid):
		presentation.RespondError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrNotFound):
		presentation.RespondError(w, http.StatusNotFound, err.Error())
	default:
		log.Printf("erro interno: %v", err)
		presentation.RespondError(w, http.StatusInternalServerError, "erro interno")
	}
}
