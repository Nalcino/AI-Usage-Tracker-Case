// Package model define os dados usados por todas as camadas da API.
package model

import "time"

// Ferramentas de IA aceitas pela API.
const (
	ToolDevin   = "devin"
	ToolCopilot = "copilot"
	ToolBedrock = "bedrock"
)

// Event é um evento de consumo já validado.
type Event struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id"`
	Tool        string    `json:"tool"`
	Quantity    float64   `json:"quantity"`
	CostUSD     float64   `json:"cost_usd"`
	Timestamp   time.Time `json:"timestamp"`
}

// EventInput é o evento como chegou no request, ainda sem validação.
// Os campos são "any" para que um tipo errado (ex.: "quantity": "dez") vire
// um erro daquele campo, junto com os demais, em vez de interromper a leitura.
type EventInput struct {
	EventID     any `json:"event_id"`
	DeveloperID any `json:"developer_id"`
	Tool        any `json:"tool"`
	Quantity    any `json:"quantity"`
	CostUSD     any `json:"cost_usd"`
	Timestamp   any `json:"timestamp"`
}

// EventPage é uma página de eventos. NextToken vazio indica a última página.
type EventPage struct {
	Items     []Event
	NextToken string
}

// ToolUsage é o consumo acumulado de uma ferramenta.
type ToolUsage struct {
	Quantity float64 `json:"quantity"`
	CostUSD  float64 `json:"cost_usd"`
	Events   int     `json:"events"`
}

// Summary é o resumo mensal de uma pessoa desenvolvedora.
type Summary struct {
	DeveloperID  string               `json:"developer_id"`
	Month        string               `json:"month"`
	TotalCostUSD float64              `json:"total_cost_usd"`
	TotalEvents  int                  `json:"total_events"`
	ByTool       map[string]ToolUsage `json:"by_tool"`
	LastActivity *time.Time           `json:"last_activity"` // null quando não há eventos no mês
}
