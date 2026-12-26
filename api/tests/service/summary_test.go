package service_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/service"
)

// TestSummarize: o resumo soma por ferramenta e acha a última atividade em qualquer ordem.
func TestSummarize(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 10, 0, 0, 0, time.UTC) }
	last := day(15)

	// O mais recente está no meio: o cálculo não pode depender da ordem.
	events := []model.Event{
		{Tool: "devin", Quantity: 0.1, CostUSD: 0.1, Timestamp: day(3)},
		{Tool: "copilot", Quantity: 30, CostUSD: 1.2, Timestamp: last},
		{Tool: "devin", Quantity: 0.2, CostUSD: 0.2, Timestamp: day(9)},
	}

	got := service.Summarize("dev-1", "2026-12", events)
	want := model.Summary{
		DeveloperID:  "dev-1",
		Month:        "2026-12",
		TotalCostUSD: 1.5,
		TotalEvents:  3,
		ByTool: map[string]model.ToolUsage{
			// 0.1 + 0.2 em float64 é 0.30000000000000004; esperamos 0.3.
			"devin":   {Quantity: 0.3, CostUSD: 0.3, Events: 2},
			"copilot": {Quantity: 30, CostUSD: 1.2, Events: 1},
		},
		LastActivity: &last,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("resumo = %+v\nesperado = %+v", got, want)
	}
}

// TestSummarize_RoundsOnlyAtTheEnd: custos menores que um centavo não se perdem na soma.
func TestSummarize_RoundsOnlyAtTheEnd(t *testing.T) {
	// Arredondando evento a evento, 0.004 viraria 0 e o total seria 0.
	events := make([]model.Event, 100)
	for i := range events {
		events[i] = model.Event{Tool: "bedrock", Quantity: 1, CostUSD: 0.004}
	}
	if got := service.Summarize("dev-1", "2026-12", events).TotalCostUSD; got != 0.4 {
		t.Errorf("total = %v, esperado 0.4", got)
	}
}

// TestSummarize_NoEvents: sem eventos, o resumo vem zerado.
func TestSummarize_NoEvents(t *testing.T) {
	got := service.Summarize("dev-1", "2026-12", nil)
	if got.TotalEvents != 0 || got.TotalCostUSD != 0 || got.LastActivity != nil {
		t.Errorf("esperava resumo zerado, veio %+v", got)
	}
	if got.ByTool == nil {
		t.Error("by_tool deve ser {} no JSON, não null")
	}
}
