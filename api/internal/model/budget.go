package model

import "time"

// Developer é uma pessoa cadastrada na visão administrativa.
type Developer struct {
	DeveloperID     string  `json:"developer_id"`
	Name            string  `json:"name"`
	MonthlyLimitUSD float64 `json:"monthly_limit_usd"`
}

// Credit é um valor extra liberado para uma pessoa em um mês.
type Credit struct {
	CreditID    string    `json:"credit_id"`
	DeveloperID string    `json:"developer_id"`
	Month       string    `json:"month"`
	AmountUSD   float64   `json:"amount_usd"`
	Reason      string    `json:"reason"`
	CreatedAt   time.Time `json:"created_at"`
}

// DeveloperInput é o cadastro como chegou no request, ainda sem validação.
type DeveloperInput struct {
	DeveloperID     any `json:"developer_id"`
	Name            any `json:"name"`
	MonthlyLimitUSD any `json:"monthly_limit_usd"`
}

// LimitInput é a troca de limite como chegou no request.
type LimitInput struct {
	MonthlyLimitUSD any `json:"monthly_limit_usd"`
}

// CreditInput é o crédito como chegou no request.
type CreditInput struct {
	CreditID  any `json:"credit_id"`
	Month     any `json:"month"`
	AmountUSD any `json:"amount_usd"`
	Reason    any `json:"reason"`
}

// Budget compara o orçamento do mês (limite + créditos) com o que foi gasto.
type Budget struct {
	MonthlyLimitUSD float64 `json:"monthly_limit_usd"`
	CreditsUSD      float64 `json:"credits_usd"`
	TotalUSD        float64 `json:"total_usd"`
	SpentUSD        float64 `json:"spent_usd"`
	Blocked         bool    `json:"blocked"` // cota da pessoa atingida; sempre false no total do time
}

// DeveloperUsage é uma linha da visão administrativa.
type DeveloperUsage struct {
	DeveloperID string               `json:"developer_id"`
	Name        string               `json:"name"`
	Budget      Budget               `json:"budget"`
	ByTool      map[string]ToolUsage `json:"by_tool"`
}

// TeamUsage é a visão administrativa de um mês: o total e cada pessoa.
type TeamUsage struct {
	Month  string           `json:"month"`
	Budget Budget           `json:"budget"`
	Items  []DeveloperUsage `json:"items"`
}

// Access responde se uma pessoa ainda pode usar as ferramentas de IA no mês.
type Access struct {
	DeveloperID string  `json:"developer_id"`
	Month       string  `json:"month"`
	Allowed     bool    `json:"allowed"`
	Reason      string  `json:"reason"` // vazio quando o uso está liberado
	Budget      *Budget `json:"budget"` // null quando a pessoa não está cadastrada
}

// DailyUsage é o custo de um dia, separado por ferramenta.
type DailyUsage struct {
	Date         string             `json:"date"`
	TotalCostUSD float64            `json:"total_cost_usd"`
	ByTool       map[string]float64 `json:"by_tool"`
}

// Dashboard complementa o resumo mensal com orçamento, créditos e consumo diário.
type Dashboard struct {
	DeveloperID string       `json:"developer_id"`
	Month       string       `json:"month"`
	Name        string       `json:"name"`   // vazio quando a pessoa não está cadastrada
	Budget      *Budget      `json:"budget"` // null quando a pessoa não está cadastrada
	Credits     []Credit     `json:"credits"`
	Daily       []DailyUsage `json:"daily"`
}
