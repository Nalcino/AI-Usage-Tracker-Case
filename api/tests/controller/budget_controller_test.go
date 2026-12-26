package controller_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
)

// CreateDeveloper guarda o cadastro e recusa developer_id repetido.
func (m *memoryRepo) CreateDeveloper(_ context.Context, developer model.Developer) error {
	for _, d := range m.developers {
		if d.DeveloperID == developer.DeveloperID {
			return model.ErrDeveloperExists
		}
	}
	m.developers = append(m.developers, developer)
	return m.err
}

// GetDeveloper busca o cadastro na lista.
func (m *memoryRepo) GetDeveloper(_ context.Context, developerID string) (model.Developer, error) {
	for _, d := range m.developers {
		if d.DeveloperID == developerID {
			return d, m.err
		}
	}
	return model.Developer{}, model.ErrDeveloperNotRegistered
}

// ListDevelopers devolve todos os cadastros.
func (m *memoryRepo) ListDevelopers(context.Context) ([]model.Developer, error) {
	return m.developers, m.err
}

// UpdateLimit troca o limite de quem está cadastrado.
func (m *memoryRepo) UpdateLimit(_ context.Context, developerID string, limit float64) (model.Developer, error) {
	for i := range m.developers {
		if m.developers[i].DeveloperID == developerID {
			m.developers[i].MonthlyLimitUSD = limit
			return m.developers[i], m.err
		}
	}
	return model.Developer{}, model.ErrDeveloperNotRegistered
}

// SaveCredit guarda o crédito e recusa credit_id repetido.
func (m *memoryRepo) SaveCredit(_ context.Context, credit model.Credit) error {
	for _, c := range m.credits {
		if c.CreditID == credit.CreditID {
			return model.ErrDuplicateCredit
		}
	}
	m.credits = append(m.credits, credit)
	return m.err
}

// ListCredits devolve os créditos da pessoa no mês.
func (m *memoryRepo) ListCredits(_ context.Context, developerID, month string) ([]model.Credit, error) {
	var found []model.Credit
	for _, c := range m.credits {
		if c.DeveloperID == developerID && c.Month == month {
			found = append(found, c)
		}
	}
	return found, m.err
}

const creditBody = `{"credit_id":"11111111-1111-4111-8111-111111111111","month":"2026-12","amount_usd":50,"reason":"projeto novo"}`

// TestAdminFlow: cadastro, troca de limite e crédito aparecem no orçamento do time e da pessoa.
func TestAdminFlow(t *testing.T) {
	api := newAPI(seededRepo())

	steps := []struct {
		method, path, body string
		want               int
	}{
		{"POST", "/admin/developers", `{"developer_id":"dev-1","name":"Ana Lima","monthly_limit_usd":80}`, 201},
		{"POST", "/admin/developers", `{"developer_id":"dev-1","name":"Outra","monthly_limit_usd":1}`, 409},
		{"PUT", "/admin/developers/dev-1/limit", `{"monthly_limit_usd":100}`, 200},
		{"POST", "/admin/developers/dev-1/credits", creditBody, 201},
		{"POST", "/admin/developers/dev-1/credits", creditBody, 409},
	}
	for _, s := range steps {
		if status, body := call(t, api, s.method, s.path, s.body); status != s.want {
			t.Fatalf("%s %s: status = %d, esperado %d (%s)", s.method, s.path, status, s.want, body)
		}
	}

	budget := `{"monthly_limit_usd":100,"credits_usd":50,"total_usd":150,"spent_usd":0.2,"blocked":false}`
	_, team := call(t, api, "GET", "/admin/developers?month=2026-12", "")
	want := `{"month":"2026-12","budget":` + budget + `,"items":[{"developer_id":"dev-1","name":"Ana Lima","budget":` + budget +
		`,"by_tool":{"copilot":{"quantity":5,"cost_usd":0.2,"events":1}}}]}`
	if team != want {
		t.Errorf("time = %s\nesperado = %s", team, want)
	}

	_, dashboard := call(t, api, "GET", "/developers/dev-1/dashboard?month=2026-12", "")
	want = `{"developer_id":"dev-1","month":"2026-12","name":"Ana Lima","budget":` + budget +
		`,"credits":[{"credit_id":"11111111-1111-4111-8111-111111111111","developer_id":"dev-1","month":"2026-12","amount_usd":50,"reason":"projeto novo","created_at":"2026-12-20T12:00:00Z"}]` +
		`,"daily":[{"date":"2026-12-10","total_cost_usd":0.2,"by_tool":{"copilot":0.2}}]}`
	if dashboard != want {
		t.Errorf("dashboard = %s\nesperado = %s", dashboard, want)
	}

	// O crédito vale só para o mês em que foi lançado.
	_, november := call(t, api, "GET", "/developers/dev-1/dashboard?month=2026-11", "")
	if !strings.Contains(november, `"credits_usd":0,"total_usd":100`) {
		t.Errorf("novembro não deveria ter o crédito de dezembro: %s", november)
	}
}

// TestAccess: a cota atingida bloqueia o uso, o crédito libera e o evento continua sendo aceito.
func TestAccess(t *testing.T) {
	api := newAPI(seededRepo())
	const path = "/developers/dev-1/access?month=2026-12"

	// Sem cadastro não há cota.
	want := `{"developer_id":"dev-1","month":"2026-12","allowed":true,"reason":"","budget":null}`
	if status, body := call(t, api, "GET", path, ""); status != 200 || body != want {
		t.Fatalf("sem cadastro: %d %s", status, body)
	}

	// O limite é igual ao gasto do mês (0.2): chegar ao total já bloqueia.
	call(t, api, "POST", "/admin/developers", `{"developer_id":"dev-1","name":"Ana Lima","monthly_limit_usd":0.2}`)
	want = `{"developer_id":"dev-1","month":"2026-12","allowed":false,"reason":"Cota mensal atingida",` +
		`"budget":{"monthly_limit_usd":0.2,"credits_usd":0,"total_usd":0.2,"spent_usd":0.2,"blocked":true}}`
	if status, body := call(t, api, "GET", path, ""); status != 200 || body != want {
		t.Fatalf("cota atingida: %d %s", status, body)
	}

	// O bloqueio vale para o uso, não para o registro do que já foi usado.
	event := `{"event_id":"22222222-2222-4222-8222-222222222222","developer_id":"dev-1","tool":"devin","quantity":1,"cost_usd":1,"timestamp":"2026-12-19T10:00:00Z"}`
	if status, body := call(t, api, "POST", "/events", event); status != 201 {
		t.Fatalf("evento de pessoa bloqueada: %d %s", status, body)
	}

	call(t, api, "POST", "/admin/developers/dev-1/credits", creditBody)
	if _, body := call(t, api, "GET", path, ""); !strings.Contains(body, `"allowed":true`) {
		t.Errorf("o crédito deveria liberar o uso: %s", body)
	}

	// Cada mês tem sua própria cota.
	if _, body := call(t, api, "GET", "/developers/dev-1/access?month=2027-01", ""); !strings.Contains(body, `"allowed":true`) {
		t.Errorf("a cota deveria renovar no mês seguinte: %s", body)
	}
	if status, _ := call(t, api, "GET", "/developers/dev-1/access?month=abc", ""); status != 400 {
		t.Errorf("mês inválido: status = %d, esperado 400", status)
	}
}

// TestAdmin_Errors: entradas inválidas e pessoas desconhecidas são recusadas.
func TestAdmin_Errors(t *testing.T) {
	tests := map[string]struct {
		method, path, body string
		status             int
		contains           string
	}{
		"cadastro vazio aponta todos os campos": {"POST", "/admin/developers", `{}`, 400,
			`{"errors":[{"field":"developer_id","message":"é obrigatório"},{"field":"name","message":"é obrigatório"},{"field":"monthly_limit_usd","message":"é obrigatório"}]}`},
		"nome longo demais":           {"POST", "/admin/developers", `{"developer_id":"x","name":"` + strings.Repeat("a", 101) + `","monthly_limit_usd":1}`, 400, `"field":"name"`},
		"limite negativo":             {"PUT", "/admin/developers/dev-1/limit", `{"monthly_limit_usd":-1}`, 400, "maior ou igual a 0"},
		"limite de desconhecido":      {"PUT", "/admin/developers/ninguem/limit", `{"monthly_limit_usd":1}`, 404, "não está cadastrado"},
		"crédito zero":                {"POST", "/admin/developers/dev-1/credits", strings.Replace(creditBody, "50", "0", 1), 400, "maior que 0"},
		"crédito com mês inválido":    {"POST", "/admin/developers/dev-1/credits", strings.Replace(creditBody, "2026-12", "2026-13", 1), 400, `"field":"month"`},
		"crédito para desconhecido":   {"POST", "/admin/developers/ninguem/credits", creditBody, 404, "não está cadastrado"},
		"mês inválido no time":        {"GET", "/admin/developers?month=abc", "", 400, `"field":"month"`},
		"dashboard de desconhecido":   {"GET", "/developers/ninguem/dashboard", "", 404, "não tem eventos"},
		"dashboard de não cadastrado": {"GET", "/developers/dev-1/dashboard", "", 200, `"budget":null,"credits":[]`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, body := call(t, newAPI(seededRepo()), tt.method, tt.path, tt.body)
			if status != tt.status || !strings.Contains(body, tt.contains) {
				t.Errorf("status = %d, corpo = %s\nesperado %d com %s", status, body, tt.status, tt.contains)
			}
		})
	}
}

// TestAdmin_DatabaseDown: com o banco fora do ar, a visão do time responde 500.
func TestAdmin_DatabaseDown(t *testing.T) {
	api := newAPI(&memoryRepo{err: errors.New("fora do ar")})
	if status, _ := call(t, api, "GET", "/admin/developers", ""); status != http.StatusInternalServerError {
		t.Errorf("status = %d, esperado 500", status)
	}
}
