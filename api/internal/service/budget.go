package service

import (
	"context"
	"errors"
	"sort"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
)

// BudgetRepository é o que as regras de orçamento precisam do banco.
type BudgetRepository interface {
	// CreateDeveloper grava o cadastro ou devolve model.ErrDeveloperExists.
	CreateDeveloper(ctx context.Context, developer model.Developer) error
	// GetDeveloper devolve o cadastro ou model.ErrDeveloperNotRegistered.
	GetDeveloper(ctx context.Context, developerID string) (model.Developer, error)
	// ListDevelopers devolve todas as pessoas cadastradas.
	ListDevelopers(ctx context.Context) ([]model.Developer, error)
	// UpdateLimit troca o limite ou devolve model.ErrDeveloperNotRegistered.
	UpdateLimit(ctx context.Context, developerID string, limit float64) (model.Developer, error)
	// SaveCredit grava o crédito ou devolve model.ErrDuplicateCredit.
	SaveCredit(ctx context.Context, credit model.Credit) error
	// ListCredits devolve os créditos de uma pessoa no mês.
	ListCredits(ctx context.Context, developerID, month string) ([]model.Credit, error)
}

// RegisterDeveloper valida e cadastra uma pessoa com seu limite mensal.
func (s *Service) RegisterDeveloper(ctx context.Context, in model.DeveloperInput) (model.Developer, error) {
	var errs fieldErrors
	developer := model.Developer{
		DeveloperID:     parseDeveloperID(in.DeveloperID, &errs),
		Name:            parseName(in.Name, &errs),
		MonthlyLimitUSD: parseNonNegative("monthly_limit_usd", in.MonthlyLimitUSD, &errs),
	}
	if err := errs.asError(); err != nil {
		return model.Developer{}, err
	}
	if err := s.repo.CreateDeveloper(ctx, developer); err != nil {
		return model.Developer{}, err
	}
	return developer, nil
}

// ChangeLimit troca o limite mensal de uma pessoa cadastrada.
func (s *Service) ChangeLimit(ctx context.Context, developerID string, in model.LimitInput) (model.Developer, error) {
	var errs fieldErrors
	developerID = parseDeveloperID(developerID, &errs)
	limit := parseNonNegative("monthly_limit_usd", in.MonthlyLimitUSD, &errs)
	if err := errs.asError(); err != nil {
		return model.Developer{}, err
	}
	return s.repo.UpdateLimit(ctx, developerID, limit)
}

// AddCredit libera um valor extra para uma pessoa em um mês.
func (s *Service) AddCredit(ctx context.Context, developerID string, in model.CreditInput) (model.Credit, error) {
	var errs fieldErrors
	credit := model.Credit{
		CreditID:    parseUUID("credit_id", in.CreditID, &errs),
		DeveloperID: parseDeveloperID(developerID, &errs),
		Month:       parseRequiredMonth(in.Month, &errs),
		AmountUSD:   parsePositive("amount_usd", in.AmountUSD, &errs),
		Reason:      parseReason(in.Reason, &errs),
		CreatedAt:   s.now().UTC(),
	}
	if err := errs.asError(); err != nil {
		return model.Credit{}, err
	}
	// Só quem está cadastrado pode receber crédito.
	if _, err := s.repo.GetDeveloper(ctx, credit.DeveloperID); err != nil {
		return model.Credit{}, err
	}
	if err := s.repo.SaveCredit(ctx, credit); err != nil {
		return model.Credit{}, err
	}
	return credit, nil
}

// TeamUsage monta a visão administrativa: consumo e orçamento de cada pessoa.
func (s *Service) TeamUsage(ctx context.Context, monthParam string) (model.TeamUsage, error) {
	var errs fieldErrors
	month := parseMonth(monthParam, s.now(), &errs)
	if err := errs.asError(); err != nil {
		return model.TeamUsage{}, err
	}

	developers, err := s.repo.ListDevelopers(ctx)
	if err != nil {
		return model.TeamUsage{}, err
	}

	team := model.TeamUsage{Month: month, Items: make([]model.DeveloperUsage, 0, len(developers))}
	for _, developer := range developers {
		usage, err := s.developerUsage(ctx, developer, month)
		if err != nil {
			return model.TeamUsage{}, err
		}
		team.Items = append(team.Items, usage)
		team.Budget = addBudgets(team.Budget, usage.Budget)
	}
	return team, nil
}

// Access diz se a pessoa ainda pode usar as ferramentas de IA. Deve ser consultado antes do uso.
func (s *Service) Access(ctx context.Context, developerID, monthParam string) (model.Access, error) {
	var errs fieldErrors
	developerID = parseDeveloperID(developerID, &errs)
	month := parseMonth(monthParam, s.now(), &errs)
	if err := errs.asError(); err != nil {
		return model.Access{}, err
	}

	access := model.Access{DeveloperID: developerID, Month: month, Allowed: true}
	developer, err := s.repo.GetDeveloper(ctx, developerID)
	if errors.Is(err, model.ErrDeveloperNotRegistered) {
		// Sem cadastro não há cota, então não há o que bloquear.
		return access, nil
	}
	if err != nil {
		return model.Access{}, err
	}

	usage, err := s.developerUsage(ctx, developer, month)
	if err != nil {
		return model.Access{}, err
	}
	access.Budget = &usage.Budget
	if usage.Budget.Blocked {
		access.Allowed = false
		access.Reason = "Cota mensal atingida"
	}
	return access, nil
}

// developerUsage busca eventos e créditos do mês e calcula o orçamento de uma pessoa.
func (s *Service) developerUsage(ctx context.Context, developer model.Developer, month string) (model.DeveloperUsage, error) {
	events, err := s.repo.ListByMonth(ctx, developer.DeveloperID, month)
	if err != nil {
		return model.DeveloperUsage{}, err
	}
	credits, err := s.repo.ListCredits(ctx, developer.DeveloperID, month)
	if err != nil {
		return model.DeveloperUsage{}, err
	}
	summary := Summarize(developer.DeveloperID, month, events)
	return model.DeveloperUsage{
		DeveloperID: developer.DeveloperID,
		Name:        developer.Name,
		Budget:      CalculateBudget(developer.MonthlyLimitUSD, credits, summary.TotalCostUSD),
		ByTool:      summary.ByTool,
	}, nil
}

// Dashboard reúne orçamento, créditos e consumo diário de uma pessoa no mês.
func (s *Service) Dashboard(ctx context.Context, developerID, monthParam string) (model.Dashboard, error) {
	var errs fieldErrors
	developerID = parseDeveloperID(developerID, &errs)
	month := parseMonth(monthParam, s.now(), &errs)
	if err := errs.asError(); err != nil {
		return model.Dashboard{}, err
	}

	events, err := s.repo.ListByMonth(ctx, developerID, month)
	if err != nil {
		return model.Dashboard{}, err
	}
	dashboard := model.Dashboard{
		DeveloperID: developerID,
		Month:       month,
		Credits:     []model.Credit{},
		Daily:       GroupByDay(events),
	}

	developer, err := s.repo.GetDeveloper(ctx, developerID)
	if errors.Is(err, model.ErrDeveloperNotRegistered) {
		// A API aceita eventos de quem não foi cadastrado: mostra o consumo sem orçamento.
		if len(events) == 0 {
			return dashboard, s.ensureHasEvents(ctx, developerID)
		}
		return dashboard, nil
	}
	if err != nil {
		return model.Dashboard{}, err
	}

	credits, err := s.repo.ListCredits(ctx, developerID, month)
	if err != nil {
		return model.Dashboard{}, err
	}
	sort.Slice(credits, func(i, j int) bool { return credits[i].CreatedAt.After(credits[j].CreatedAt) })

	budget := CalculateBudget(developer.MonthlyLimitUSD, credits, Summarize(developerID, month, events).TotalCostUSD)
	dashboard.Name = developer.Name
	dashboard.Budget = &budget
	dashboard.Credits = append(dashboard.Credits, credits...)
	return dashboard, nil
}

// CalculateBudget soma limite e créditos e bloqueia quando o gasto do mês chega ao total.
func CalculateBudget(limit float64, credits []model.Credit, spent float64) model.Budget {
	budget := model.Budget{MonthlyLimitUSD: limit, SpentUSD: spent}
	for _, credit := range credits {
		budget.CreditsUSD += credit.AmountUSD
	}
	budget.CreditsUSD = round(budget.CreditsUSD, 2)
	budget.TotalUSD = round(limit+budget.CreditsUSD, 2)
	budget.Blocked = budget.SpentUSD >= budget.TotalUSD
	return budget
}

// addBudgets soma dois orçamentos, para chegar ao total do time.
func addBudgets(a, b model.Budget) model.Budget {
	return model.Budget{
		MonthlyLimitUSD: round(a.MonthlyLimitUSD+b.MonthlyLimitUSD, 2),
		CreditsUSD:      round(a.CreditsUSD+b.CreditsUSD, 2),
		TotalUSD:        round(a.TotalUSD+b.TotalUSD, 2),
		SpentUSD:        round(a.SpentUSD+b.SpentUSD, 2),
	}
}

// GroupByDay soma os custos por dia (UTC), em ordem. Dias sem uso não aparecem.
func GroupByDay(events []model.Event) []model.DailyUsage {
	byDate := map[string]model.DailyUsage{}
	for _, event := range events {
		date := event.Timestamp.UTC().Format("2006-01-02")
		day, found := byDate[date]
		if !found {
			day = model.DailyUsage{Date: date, ByTool: map[string]float64{}}
		}
		day.TotalCostUSD += event.CostUSD
		day.ByTool[event.Tool] += event.CostUSD
		byDate[date] = day
	}

	days := make([]model.DailyUsage, 0, len(byDate))
	for _, day := range byDate {
		day.TotalCostUSD = round(day.TotalCostUSD, 2)
		for tool, cost := range day.ByTool {
			day.ByTool[tool] = round(cost, 2)
		}
		days = append(days, day)
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Date < days[j].Date })
	return days
}
