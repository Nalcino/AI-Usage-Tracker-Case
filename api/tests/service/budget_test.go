package service_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/service"
)

// TestCalculateBudget: o orçamento soma limite e créditos, sem sobras de ponto flutuante.
func TestCalculateBudget(t *testing.T) {
	credits := []model.Credit{{AmountUSD: 0.1}, {AmountUSD: 0.2}}
	got := service.CalculateBudget(100, credits, 120)
	want := model.Budget{MonthlyLimitUSD: 100, CreditsUSD: 0.3, TotalUSD: 100.3, SpentUSD: 120, Blocked: true}
	if got != want {
		t.Errorf("orçamento = %+v, esperado %+v", got, want)
	}
}

// TestGroupByDay: soma por dia e ferramenta, em ordem de data e usando UTC.
func TestGroupByDay(t *testing.T) {
	brasilia := time.FixedZone("BRT", -3*60*60)
	events := []model.Event{
		{Tool: "devin", CostUSD: 5, Timestamp: time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)},
		{Tool: "devin", CostUSD: 0.1, Timestamp: time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)},
		{Tool: "devin", CostUSD: 0.2, Timestamp: time.Date(2026, 12, 3, 18, 0, 0, 0, time.UTC)},
		// 22h do dia 2 em Brasília já é dia 3 em UTC.
		{Tool: "copilot", CostUSD: 1, Timestamp: time.Date(2026, 12, 2, 22, 0, 0, 0, brasilia)},
	}
	want := []model.DailyUsage{
		{Date: "2026-12-03", TotalCostUSD: 1.3, ByTool: map[string]float64{"devin": 0.3, "copilot": 1}},
		{Date: "2026-12-10", TotalCostUSD: 5, ByTool: map[string]float64{"devin": 5}},
	}
	if got := service.GroupByDay(events); !reflect.DeepEqual(got, want) {
		t.Errorf("dias = %+v\nesperado = %+v", got, want)
	}
}
