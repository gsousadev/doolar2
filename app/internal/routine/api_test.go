package routine_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/gsousadev/doolar2/internal/routine/application"
	"github.com/gsousadev/doolar2/internal/routine/domain"
	"github.com/gsousadev/doolar2/internal/routine/infrastructure/postgres"
	"github.com/gsousadev/doolar2/internal/routine/presentation"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memory map[uuid.UUID]*domain.FamilyRoutine

func (m memory) Save(_ context.Context, r *domain.FamilyRoutine) error { m[r.ID] = r; return nil }
func (m memory) FindByID(_ context.Context, id uuid.UUID) (*domain.FamilyRoutine, error) {
	if r, ok := m[id]; ok {
		return r, nil
	}
	return nil, domain.ErrNotFound
}

func TestAPI_InMemory(t *testing.T) { testAPI(t, memory{}) }

// Precisa de um banco: TEST_DATABASE_URL=postgres://... go test ./...
func TestAPI_Postgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL não definida")
	}
	pool, err := pgxpool.New(t.Context(), url)
	require.NoError(t, err)
	defer pool.Close()
	require.NoError(t, postgres.Migrate(t.Context(), pool))
	require.NoError(t, postgres.Migrate(t.Context(), pool), "migrar de novo não pode falhar")
	testAPI(t, postgres.NewFamilyRoutineRepository(pool))
}

type block struct {
	Variation  string
	Activities []struct {
		Title        string
		Participants []string
	}
	Ideas, Cards []struct{ Title string }
}

type day struct {
	Modes     map[string]string
	Occasions []struct{ Key string }
	Blocks    []block
}

func testAPI(t *testing.T, repository domain.FamilyRoutineRepository) {
	mux := http.NewServeMux()
	presentation.NewRoutineHandler(application.NewRoutineService(repository)).Register(mux)
	call := func(method, path, body string, status int, data any) {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		require.Equal(t, status, w.Code, w.Body.String())
		if data != nil {
			require.NoError(t, json.NewDecoder(bytes.NewReader(w.Body.Bytes())).Decode(&struct{ Data any }{data}))
		}
	}
	raw, err := os.ReadFile("../../examples/familia-exemplo.json")
	require.NoError(t, err)
	example := string(raw)

	var created, read map[string]any
	call("POST", "/routines", example, http.StatusCreated, &created)
	path := "/routines/" + created["id"].(string)
	call("GET", path, "", http.StatusOK, &read)
	assert.Equal(t, created, read, "o que foi lido difere do que foi gravado")

	var got day
	call("GET", path+"/days/2027-02-13?ritmo=leve", "", http.StatusOK, &got) // segundo sábado, com aulas
	assert.Equal(t, map[string]string{"escola": "aulas", "ritmo": "leve"}, got.Modes)
	require.Len(t, got.Blocks, 3)
	assert.Equal(t, "leve", got.Blocks[0].Variation)
	assert.Equal(t, "Manhã livre", got.Blocks[0].Cards[0].Title)
	assert.Equal(t, "passeio", got.Blocks[1].Variation)
	assert.Equal(t, "Ir ao parque", got.Blocks[1].Ideas[0].Title)
	assert.Equal(t, []string{"ana", "beto", "caio", "lia"}, got.Blocks[1].Activities[0].Participants)
	assert.Equal(t, "base", got.Blocks[2].Variation)
	require.Len(t, got.Occasions, 1)

	// regravar troca tudo, sem sobras da versão anterior
	changed := strings.Replace(example, "Café em família", "Café da manhã", 1)
	call("PUT", path, changed, http.StatusOK, nil)
	got = day{}
	call("GET", path+"/days/2027-01-04", "", http.StatusOK, &got)
	require.Len(t, got.Blocks[0].Activities, 2)
	assert.Equal(t, "Café da manhã", got.Blocks[0].Activities[0].Title)

	call("PUT", path, strings.Replace(example, `"member": "ana"`, `"member": "zeca"`, 1), http.StatusUnprocessableEntity, nil)
	call("POST", "/routines", `{"familia": "x"}`, http.StatusBadRequest, nil)
	call("GET", path+"/days/2027-02-30", "", http.StatusBadRequest, nil)
	call("GET", path+"/days/2027-02-13?escola=greve", "", http.StatusUnprocessableEntity, nil)
	call("GET", "/routines/"+uuid.NewString(), "", http.StatusNotFound, nil)
	call("PUT", "/routines/"+uuid.NewString(), example, http.StatusNotFound, nil)
}
