// Package controller traduz HTTP: lê o request, chama o service e monta a resposta.
package controller

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/service"
)

const (
	maxBodyBytes  = 64 << 10 // 64 KB: um evento tem menos de 1 KB
	healthTimeout = 2 * time.Second
)

// Controller atende as rotas da API usando o service.
type Controller struct {
	service *service.Service
	logger  *slog.Logger
}

// New monta as rotas da API.
func New(svc *service.Service, logger *slog.Logger) http.Handler {
	c := &Controller{service: svc, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", c.createEvent)
	mux.HandleFunc("GET /developers/{developer_id}/events", c.listEvents)
	mux.HandleFunc("GET /developers/{developer_id}/summary", c.getSummary)
	mux.HandleFunc("GET /health", c.health)

	// Extras do case: dashboard e visão administrativa.
	mux.HandleFunc("GET /developers/{developer_id}/dashboard", c.getDashboard)
	mux.HandleFunc("GET /developers/{developer_id}/access", c.getAccess)
	mux.HandleFunc("GET /admin/developers", c.getTeamUsage)
	mux.HandleFunc("POST /admin/developers", c.createDeveloper)
	mux.HandleFunc("PUT /admin/developers/{developer_id}/limit", c.updateLimit)
	mux.HandleFunc("POST /admin/developers/{developer_id}/credits", c.createCredit)

	return logRequests(logger, mux)
}

// createEvent atende POST /events: lê o JSON e registra o evento.
func (c *Controller) createEvent(w http.ResponseWriter, r *http.Request) {
	var input model.EventInput
	if !c.readJSON(w, r, &input) {
		return
	}

	event, err := c.service.RegisterEvent(r.Context(), input)
	if err != nil {
		c.handleError(w, r, err)
		return
	}
	c.writeJSON(w, r, http.StatusCreated, event)
}

// eventResponse é o item da listagem. Não repete o developer_id, que está na URL.
type eventResponse struct {
	EventID   string    `json:"event_id"`
	Tool      string    `json:"tool"`
	Quantity  float64   `json:"quantity"`
	CostUSD   float64   `json:"cost_usd"`
	Timestamp time.Time `json:"timestamp"`
}

// listResponse é o corpo da listagem de eventos.
type listResponse struct {
	Items     []eventResponse `json:"items"`
	NextToken string          `json:"next_token,omitempty"`
}

// listEvents atende GET /developers/{developer_id}/events.
func (c *Controller) listEvents(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page, err := c.service.ListEvents(r.Context(), r.PathValue("developer_id"), query.Get("limit"), query.Get("next_token"))
	if err != nil {
		c.handleError(w, r, err)
		return
	}

	response := listResponse{Items: make([]eventResponse, len(page.Items)), NextToken: page.NextToken}
	for i, event := range page.Items {
		response.Items[i] = eventResponse{
			EventID:   event.EventID,
			Tool:      event.Tool,
			Quantity:  event.Quantity,
			CostUSD:   event.CostUSD,
			Timestamp: event.Timestamp,
		}
	}
	c.writeJSON(w, r, http.StatusOK, response)
}

// getSummary atende GET /developers/{developer_id}/summary.
func (c *Controller) getSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := c.service.MonthlySummary(r.Context(), r.PathValue("developer_id"), r.URL.Query().Get("month"))
	if err != nil {
		c.handleError(w, r, err)
		return
	}
	c.writeJSON(w, r, http.StatusOK, summary)
}

// health atende GET /health: 200 se o banco responde, 503 se não.
func (c *Controller) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
	defer cancel()

	if err := c.service.Healthy(ctx); err != nil {
		c.logger.ErrorContext(r.Context(), "health check falhou", "request_id", requestID(r), "error", err)
		c.writeJSON(w, r, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	c.writeJSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
}

// handleError é o único lugar que converte erros do service em status HTTP.
func (c *Controller) handleError(w http.ResponseWriter, r *http.Request, err error) {
	var validation *model.ValidationError
	switch {
	case errors.As(err, &validation):
		c.writeErrors(w, r, http.StatusBadRequest, validation.Fields...)
	case errors.Is(err, model.ErrDuplicateEvent):
		c.writeErrors(w, r, http.StatusConflict, model.FieldError{Field: "event_id", Message: "já foi registrado"})
	case errors.Is(err, model.ErrDeveloperNotFound):
		c.writeErrors(w, r, http.StatusNotFound, model.FieldError{Field: "developer_id", Message: "não tem eventos registrados"})
	case errors.Is(err, model.ErrDeveloperNotRegistered):
		c.writeErrors(w, r, http.StatusNotFound, model.FieldError{Field: "developer_id", Message: "não está cadastrado"})
	case errors.Is(err, model.ErrDeveloperExists):
		c.writeErrors(w, r, http.StatusConflict, model.FieldError{Field: "developer_id", Message: "já está cadastrado"})
	case errors.Is(err, model.ErrDuplicateCredit):
		c.writeErrors(w, r, http.StatusConflict, model.FieldError{Field: "credit_id", Message: "já foi registrado"})
	default:
		// O detalhe vai só para o log; o cliente não deve ver erros internos.
		c.logger.ErrorContext(r.Context(), "erro interno", "request_id", requestID(r), "error", err)
		c.writeErrors(w, r, http.StatusInternalServerError, model.FieldError{Message: "erro interno, tente novamente"})
	}
}

// writeErrors registra a recusa no log e responde com a lista de erros.
func (c *Controller) writeErrors(w http.ResponseWriter, r *http.Request, status int, errs ...model.FieldError) {
	if status < http.StatusInternalServerError {
		c.logger.WarnContext(r.Context(), "request recusado", "request_id", requestID(r), "status", status, "errors", errs)
	}
	c.writeJSON(w, r, status, map[string][]model.FieldError{"errors": errs})
}

// writeJSON envia a resposta em JSON com o status informado.
func (c *Controller) writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		c.logger.ErrorContext(r.Context(), "falha ao escrever resposta", "request_id", requestID(r), "error", err)
	}
}

// readJSON lê o corpo para target. Se não conseguir, já responde o erro e devolve false.
func (c *Controller) readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	err := decodeJSON(w, r, target)
	if err == nil {
		return true
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		c.writeErrors(w, r, http.StatusRequestEntityTooLarge, model.FieldError{Field: "body", Message: "é grande demais"})
		return false
	}
	c.writeErrors(w, r, http.StatusBadRequest, model.FieldError{Field: "body", Message: "deve ser um objeto JSON válido"})
	return false
}

// decodeJSON lê exatamente um valor JSON, com tamanho limitado.
func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return err
		}
		return errors.New("conteúdo extra depois do JSON")
	}
	return nil
}
