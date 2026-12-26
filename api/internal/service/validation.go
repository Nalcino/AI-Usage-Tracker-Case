package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
)

const (
	defaultLimit = 20
	maxLimit     = 100

	maxDeveloperIDLength = 256
	maxTextLength        = 100
	// Limites de sanidade: evitam gravar números que o DynamoDB não suporta.
	maxAmount = 1e12
	minAmount = 1e-100 // menor valor aceito acima de zero

	monthLayout = "2006-01" // em Go, o formato é escrito com uma data de exemplo

	msgRequired = "é obrigatório"
)

// fieldErrors acumula os erros para que a resposta traga todos de uma vez.
type fieldErrors []model.FieldError

// add inclui o problema de um campo na lista.
func (e *fieldErrors) add(field, message string) {
	*e = append(*e, model.FieldError{Field: field, Message: message})
}

// asError devolve um ValidationError, ou nil se não houve problemas.
func (e fieldErrors) asError() error {
	if len(e) == 0 {
		return nil
	}
	return &model.ValidationError{Fields: e}
}

// ValidateEvent confere todos os campos e devolve o evento normalizado.
// Recebe "now" como parâmetro para que os testes controlem o relógio.
func ValidateEvent(in model.EventInput, now time.Time) (model.Event, error) {
	var errs fieldErrors

	event := model.Event{
		EventID:     parseUUID("event_id", in.EventID, &errs),
		DeveloperID: parseDeveloperID(in.DeveloperID, &errs),
		Tool:        parseTool(in.Tool, &errs),
		Quantity:    parsePositive("quantity", in.Quantity, &errs),
		CostUSD:     parseNonNegative("cost_usd", in.CostUSD, &errs),
		Timestamp:   parseTimestamp(in.Timestamp, now, &errs),
	}

	if err := errs.asError(); err != nil {
		return model.Event{}, err
	}
	return event, nil
}

// parseUUID exige um UUID no formato padrão.
func parseUUID(field string, value any, errs *fieldErrors) string {
	text, ok := requiredText(field, value, errs)
	if !ok {
		return ""
	}
	id, err := uuid.Parse(text)
	// uuid.Parse aceita outros formatos (sem hífens, entre chaves); exigimos o padrão.
	if err != nil || len(text) != 36 {
		errs.add(field, "deve ser um UUID válido")
		return ""
	}
	// String() devolve em minúsculas: o mesmo UUID em maiúsculas também é duplicado.
	return id.String()
}

// parseDeveloperID exige um texto não vazio e de tamanho razoável.
func parseDeveloperID(value any, errs *fieldErrors) string {
	text, ok := requiredText("developer_id", value, errs)
	if !ok {
		return ""
	}
	if len(text) > maxDeveloperIDLength {
		errs.add("developer_id", fmt.Sprintf("deve ter no máximo %d caracteres", maxDeveloperIDLength))
		return ""
	}
	return text
}

// parseTool aceita só as ferramentas conhecidas.
func parseTool(value any, errs *fieldErrors) string {
	text, ok := requiredText("tool", value, errs)
	if !ok {
		return ""
	}
	switch text {
	case model.ToolDevin, model.ToolCopilot, model.ToolBedrock:
		return text
	default:
		errs.add("tool", "deve ser um de: devin, copilot, bedrock")
		return ""
	}
}

// parsePositive exige um número maior que 0.
func parsePositive(field string, value any, errs *fieldErrors) float64 {
	number, ok := parseNumber(field, value, errs)
	if ok && number <= 0 {
		errs.add(field, "deve ser maior que 0")
	}
	return number
}

// parseNonNegative exige um número maior ou igual a 0.
func parseNonNegative(field string, value any, errs *fieldErrors) float64 {
	number, ok := parseNumber(field, value, errs)
	if ok && number < 0 {
		errs.add(field, "deve ser maior ou igual a 0")
	}
	return number
}

// parseNumber exige um número que o DynamoDB consiga guardar.
func parseNumber(field string, value any, errs *fieldErrors) (float64, bool) {
	if value == nil {
		errs.add(field, msgRequired)
		return 0, false
	}
	number, ok := value.(float64)
	switch {
	case !ok:
		errs.add(field, "deve ser um número")
	case number > maxAmount:
		errs.add(field, "deve ser no máximo 1000000000000")
	case number > 0 && number < minAmount:
		errs.add(field, "é pequeno demais")
	default:
		return number, true
	}
	return 0, false
}

// parseName exige um nome não vazio e de tamanho razoável.
func parseName(value any, errs *fieldErrors) string {
	text, ok := requiredText("name", value, errs)
	if ok {
		checkLength("name", text, errs)
	}
	return text
}

// parseReason aceita um motivo opcional.
func parseReason(value any, errs *fieldErrors) string {
	if value == nil || value == "" {
		return ""
	}
	text, ok := requiredText("reason", value, errs)
	if ok {
		checkLength("reason", text, errs)
	}
	return text
}

// checkLength limita o tamanho dos textos livres.
func checkLength(field, text string, errs *fieldErrors) {
	if utf8.RuneCountInString(text) > maxTextLength {
		errs.add(field, fmt.Sprintf("deve ter no máximo %d caracteres", maxTextLength))
	}
}

// parseTimestamp exige uma data ISO-8601 que não esteja no futuro e a converte para UTC.
func parseTimestamp(value any, now time.Time, errs *fieldErrors) time.Time {
	text, ok := requiredText("timestamp", value, errs)
	if !ok {
		return time.Time{}
	}
	timestamp, err := time.Parse(time.RFC3339, text)
	if err != nil {
		errs.add("timestamp", "deve estar no formato ISO-8601 (ex.: 2026-12-15T10:30:00Z)")
		return time.Time{}
	}
	if timestamp.After(now) {
		errs.add("timestamp", "não pode estar no futuro")
		return time.Time{}
	}
	return timestamp.UTC()
}

// requiredText garante que o valor é um texto não vazio.
func requiredText(field string, value any, errs *fieldErrors) (string, bool) {
	if value == nil {
		errs.add(field, msgRequired)
		return "", false
	}
	text, ok := value.(string)
	if !ok {
		errs.add(field, "deve ser um texto")
		return "", false
	}
	text = strings.TrimSpace(text)
	if text == "" {
		errs.add(field, msgRequired)
		return "", false
	}
	return text, true
}

// parseLimit usa o padrão quando o parâmetro não é informado.
func parseLimit(value string, errs *fieldErrors) int {
	if value == "" {
		return defaultLimit
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 1 || limit > maxLimit {
		errs.add("limit", fmt.Sprintf("deve ser um número inteiro entre 1 e %d", maxLimit))
		return 0
	}
	return limit
}

// parseMonth usa o mês corrente (UTC) quando o parâmetro não é informado.
func parseMonth(value string, now time.Time, errs *fieldErrors) string {
	if value == "" {
		return now.UTC().Format(monthLayout)
	}
	return parseRequiredMonth(value, errs)
}

// parseRequiredMonth exige um mês no formato AAAA-MM.
func parseRequiredMonth(value any, errs *fieldErrors) string {
	text, ok := requiredText("month", value, errs)
	if !ok {
		return ""
	}
	if _, err := time.Parse(monthLayout, text); err != nil {
		errs.add("month", "deve estar no formato AAAA-MM (ex.: 2026-12)")
		return ""
	}
	return text
}
