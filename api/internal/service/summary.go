package service

import (
	"math"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
)

// Summarize soma os eventos de um mês. É uma função pura: não acessa banco nem
// relógio, só transforma a lista recebida. Isso a torna simples de testar.
func Summarize(developerID, month string, events []model.Event) model.Summary {
	summary := model.Summary{
		DeveloperID: developerID,
		Month:       month,
		TotalEvents: len(events),
		ByTool:      map[string]model.ToolUsage{},
	}

	for _, event := range events {
		summary.TotalCostUSD += event.CostUSD

		usage := summary.ByTool[event.Tool]
		usage.Quantity += event.Quantity
		usage.CostUSD += event.CostUSD
		usage.Events++
		summary.ByTool[event.Tool] = usage

		if summary.LastActivity == nil || event.Timestamp.After(*summary.LastActivity) {
			last := event.Timestamp
			summary.LastActivity = &last
		}
	}

	// Arredonda só no final: arredondar cada evento acumularia erro, e somar
	// float64 sem arredondar devolveria valores como 0.30000000000000004.
	summary.TotalCostUSD = round(summary.TotalCostUSD, 2)
	for tool, usage := range summary.ByTool {
		usage.CostUSD = round(usage.CostUSD, 2)
		usage.Quantity = round(usage.Quantity, 6)
		summary.ByTool[tool] = usage
	}
	return summary
}

// round arredonda para a quantidade de casas decimais informada.
func round(value float64, places int) float64 {
	factor := math.Pow10(places)
	return math.Round(value*factor) / factor
}
