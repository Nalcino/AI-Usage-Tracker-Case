package controller_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/controller"
	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/service"
)

// memoryRepo substitui o DynamoDB para testar rotas e regras juntas.
type memoryRepo struct {
	events     []model.Event
	developers []model.Developer
	credits    []model.Credit
	err        error // quando preenchido, simula o banco fora do ar
}

// Save guarda o evento na lista e recusa event_id repetido.
func (m *memoryRepo) Save(_ context.Context, event model.Event) error {
	if m.err != nil {
		return m.err
	}
	for _, e := range m.events {
		if e.EventID == event.EventID {
			return model.ErrDuplicateEvent
		}
	}
	m.events = append(m.events, event)
	return nil
}

// List devolve os eventos da pessoa, do mais recente para o mais antigo.
func (m *memoryRepo) List(_ context.Context, developerID string, limit int, token string) (model.EventPage, error) {
	if token == "invalido" {
		return model.EventPage{}, model.ErrInvalidToken
	}
	var found []model.Event
	for _, e := range m.events {
		if e.DeveloperID == developerID {
			found = append(found, e)
		}
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Timestamp.After(found[j].Timestamp) })
	if len(found) > limit {
		return model.EventPage{Items: found[:limit], NextToken: "proxima"}, m.err
	}
	return model.EventPage{Items: found}, m.err
}

// ListByMonth devolve os eventos da pessoa no mês.
func (m *memoryRepo) ListByMonth(_ context.Context, developerID, month string) ([]model.Event, error) {
	var found []model.Event
	for _, e := range m.events {
		if e.DeveloperID == developerID && e.Timestamp.Format("2006-01") == month {
			found = append(found, e)
		}
	}
	return found, m.err
}

// Ping devolve o erro simulado, se houver.
func (m *memoryRepo) Ping(context.Context) error { return m.err }

// newAPI monta a API com o repositório em memória e o relógio fixo em 20/12/2026.
func newAPI(repo *memoryRepo) http.Handler {
	now := func() time.Time { return time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC) }
	return controller.New(service.New(repo, now), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// call faz um request e devolve o status e o corpo da resposta.
func call(t *testing.T, api http.Handler, method, path, body string) (int, string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	api.ServeHTTP(recorder, httptest.NewRequest(method, path, strings.NewReader(body)))
	return recorder.Code, strings.TrimSpace(recorder.Body.String())
}

const validEvent = `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}`

// TestCreateEvent: evento válido é gravado (201) e o reenvio é recusado (409).
func TestCreateEvent(t *testing.T) {
	repo := &memoryRepo{}
	api := newAPI(repo)

	status, body := call(t, api, "POST", "/events", validEvent)
	if status != http.StatusCreated || body != validEvent {
		t.Fatalf("status = %d, corpo = %s", status, body)
	}

	status, _ = call(t, api, "POST", "/events", validEvent)
	if status != http.StatusConflict {
		t.Errorf("duplicado: status = %d, esperado 409", status)
	}
	if len(repo.events) != 1 {
		t.Errorf("eventos gravados = %d, esperado 1", len(repo.events))
	}
}

// TestCreateEvent_InvalidReturnsAllErrors: evento inválido recebe 400 com todos os erros e não é gravado.
func TestCreateEvent_InvalidReturnsAllErrors(t *testing.T) {
	repo := &memoryRepo{}
	invalid := strings.NewReplacer(`"devin"`, `"chatgpt"`, `12.5`, `0`).Replace(validEvent)

	status, body := call(t, newAPI(repo), "POST", "/events", invalid)
	want := `{"errors":[{"field":"tool","message":"deve ser um de: devin, copilot, bedrock"},{"field":"quantity","message":"deve ser maior que 0"}]}`
	if status != http.StatusBadRequest || body != want {
		t.Errorf("status = %d, corpo = %s", status, body)
	}
	if len(repo.events) != 0 {
		t.Error("evento inválido não pode ser gravado")
	}
}

// TestCreateEvent_BadBody: corpos que não são um único objeto JSON são recusados.
func TestCreateEvent_BadBody(t *testing.T) {
	tests := map[string]struct {
		body string
		want int
	}{
		"json quebrado": {`{"event_id":`, http.StatusBadRequest},
		"vazio":         {``, http.StatusBadRequest},
		"lista":         {`[]`, http.StatusBadRequest},
		"dois objetos":  {validEvent + validEvent, http.StatusBadRequest},
		"grande demais": {`{"tool":"` + strings.Repeat("a", 70_000) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if status, body := call(t, newAPI(&memoryRepo{}), "POST", "/events", tt.body); status != tt.want {
				t.Errorf("status = %d, esperado %d (%s)", status, tt.want, body)
			}
		})
	}
}

// seededRepo cria um repositório com eventos de duas pessoas em dois meses.
func seededRepo() *memoryRepo {
	at := func(month time.Month, day int) time.Time { return time.Date(2026, month, day, 9, 0, 0, 0, time.UTC) }
	return &memoryRepo{events: []model.Event{
		{EventID: "antigo", DeveloperID: "dev-1", Tool: "devin", Quantity: 1, CostUSD: 2, Timestamp: at(11, 10)},
		{EventID: "recente", DeveloperID: "dev-1", Tool: "copilot", Quantity: 5, CostUSD: 0.2, Timestamp: at(12, 10)},
		{EventID: "so-novembro", DeveloperID: "dev-2", Tool: "bedrock", Quantity: 9, CostUSD: 1, Timestamp: at(11, 5)},
	}}
}

// TestQueries_Status: cada consulta responde com o status HTTP adequado.
func TestQueries_Status(t *testing.T) {
	tests := []struct {
		path string
		want int
	}{
		{"/developers/dev-1/events", 200},
		{"/developers/dev-1/events?limit=100", 200},
		{"/developers/dev-1/events?limit=101", 400},
		{"/developers/dev-1/events?limit=0", 400},
		{"/developers/dev-1/events?limit=abc", 400},
		{"/developers/dev-1/events?next_token=invalido", 400},
		{"/developers/ninguem/events", 404},
		{"/developers/dev-1/summary?month=abc", 400},
		{"/developers/dev-1/summary?month=2026-13", 400},
		{"/developers/ninguem/summary", 404},
		{"/health", 200},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if status, body := call(t, newAPI(seededRepo()), "GET", tt.path, ""); status != tt.want {
				t.Errorf("status = %d, esperado %d (%s)", status, tt.want, body)
			}
		})
	}
}

// TestListEvents_Response: a listagem segue o formato JSON do case e informa a próxima página.
func TestListEvents_Response(t *testing.T) {
	_, body := call(t, newAPI(seededRepo()), "GET", "/developers/dev-1/events?limit=1", "")
	want := `{"items":[{"event_id":"recente","tool":"copilot","quantity":5,"cost_usd":0.2,"timestamp":"2026-12-10T09:00:00Z"}],"next_token":"proxima"}`
	if body != want {
		t.Errorf("corpo = %s\nesperado = %s", body, want)
	}
}

// TestSummary_Response: o resumo usa o mês corrente por padrão e devolve zeros em mês sem uso.
func TestSummary_Response(t *testing.T) {
	tests := map[string]struct{ path, want string }{
		"sem month usa o mês corrente": {
			"/developers/dev-1/summary",
			`{"developer_id":"dev-1","month":"2026-12","total_cost_usd":0.2,"total_events":1,"by_tool":{"copilot":{"quantity":5,"cost_usd":0.2,"events":1}},"last_activity":"2026-12-10T09:00:00Z"}`,
		},
		"mês sem uso devolve zeros": {
			"/developers/dev-2/summary?month=2026-12",
			`{"developer_id":"dev-2","month":"2026-12","total_cost_usd":0,"total_events":0,"by_tool":{},"last_activity":null}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, body := call(t, newAPI(seededRepo()), "GET", tt.path, "")
			if status != http.StatusOK || body != tt.want {
				t.Errorf("status = %d, corpo = %s\nesperado = %s", status, body, tt.want)
			}
		})
	}
}

// TestDatabaseDown: com o banco fora do ar, a API responde 500/503 sem expor o erro interno.
func TestDatabaseDown(t *testing.T) {
	api := newAPI(&memoryRepo{err: errors.New("senha-interna: conexão recusada")})

	status, body := call(t, api, "POST", "/events", validEvent)
	if status != http.StatusInternalServerError {
		t.Errorf("status = %d, esperado 500", status)
	}
	if strings.Contains(body, "conexão recusada") {
		t.Errorf("a resposta vazou o erro interno: %s", body)
	}
	if !json.Valid([]byte(body)) {
		t.Errorf("a resposta de erro deve ser JSON: %s", body)
	}
	if status, _ := call(t, api, "GET", "/health", ""); status != http.StatusServiceUnavailable {
		t.Errorf("health: status = %d, esperado 503", status)
	}
}
