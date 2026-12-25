// Package service contém as regras de negócio: validação e cálculo do resumo.
// Não conhece HTTP nem DynamoDB.
package service

import (
	"context"
	"errors"
	"time"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
)

// Repository é tudo o que o service precisa do banco. As interfaces ficam aqui, em
// quem usa, e permitem trocar o DynamoDB por uma versão em memória nos testes.
type Repository interface {
	EventRepository
	BudgetRepository
}

// EventRepository é o que as regras de eventos precisam do banco.
type EventRepository interface {
	// Save grava o evento ou devolve model.ErrDuplicateEvent.
	Save(ctx context.Context, event model.Event) error
	// List devolve uma página, do evento mais recente para o mais antigo.
	List(ctx context.Context, developerID string, limit int, token string) (model.EventPage, error)
	// ListByMonth devolve todos os eventos do mês (AAAA-MM).
	ListByMonth(ctx context.Context, developerID, month string) ([]model.Event, error)
	// Ping confirma que o banco está acessível.
	Ping(ctx context.Context) error
}

// Service aplica as regras de negócio sobre os eventos.
type Service struct {
	repo Repository
	now  func() time.Time
}

// New cria o service. "now" é o relógio, trocado por um fixo nos testes.
func New(repo Repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

// RegisterEvent valida e grava um evento.
func (s *Service) RegisterEvent(ctx context.Context, in model.EventInput) (model.Event, error) {
	event, err := ValidateEvent(in, s.now())
	if err != nil {
		return model.Event{}, err
	}
	if err := s.repo.Save(ctx, event); err != nil {
		return model.Event{}, err
	}
	return event, nil
}

// ListEvents devolve uma página de eventos de uma pessoa.
func (s *Service) ListEvents(ctx context.Context, developerID, limitParam, token string) (model.EventPage, error) {
	var errs fieldErrors
	developerID = parseDeveloperID(developerID, &errs)
	limit := parseLimit(limitParam, &errs)
	if err := errs.asError(); err != nil {
		return model.EventPage{}, err
	}

	page, err := s.repo.List(ctx, developerID, limit, token)
	if errors.Is(err, model.ErrInvalidToken) {
		errs.add("next_token", "é inválido")
		return model.EventPage{}, errs.asError()
	}
	if err != nil {
		return model.EventPage{}, err
	}
	// Com token, uma página vazia é só o fim da lista.
	if len(page.Items) == 0 && token == "" {
		return model.EventPage{}, model.ErrDeveloperNotFound
	}
	return page, nil
}

// MonthlySummary calcula o resumo do mês. Quem tem eventos só em outros meses
// recebe um resumo zerado; quem nunca teve eventos recebe ErrDeveloperNotFound.
func (s *Service) MonthlySummary(ctx context.Context, developerID, monthParam string) (model.Summary, error) {
	var errs fieldErrors
	developerID = parseDeveloperID(developerID, &errs)
	month := parseMonth(monthParam, s.now(), &errs)
	if err := errs.asError(); err != nil {
		return model.Summary{}, err
	}

	events, err := s.repo.ListByMonth(ctx, developerID, month)
	if err != nil {
		return model.Summary{}, err
	}
	if len(events) == 0 {
		if err := s.ensureHasEvents(ctx, developerID); err != nil {
			return model.Summary{}, err
		}
	}
	return Summarize(developerID, month, events), nil
}

// ensureHasEvents devolve ErrDeveloperNotFound se a pessoa nunca teve eventos.
func (s *Service) ensureHasEvents(ctx context.Context, developerID string) error {
	page, err := s.repo.List(ctx, developerID, 1, "")
	if err != nil {
		return err
	}
	if len(page.Items) == 0 {
		return model.ErrDeveloperNotFound
	}
	return nil
}

// Healthy confirma que a API consegue acessar o banco.
func (s *Service) Healthy(ctx context.Context) error {
	return s.repo.Ping(ctx)
}
