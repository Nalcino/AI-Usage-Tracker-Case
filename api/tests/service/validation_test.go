package service_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/service"
)

var testNow = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

// validInput devolve um evento válido, que cada teste altera como precisa.
func validInput() model.EventInput {
	return model.EventInput{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    12.5,
		CostUSD:     28.13,
		Timestamp:   "2026-12-15T10:30:00Z",
	}
}

// fieldsOf extrai os nomes dos campos com erro.
func fieldsOf(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}
	var validation *model.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("esperava ValidationError, veio %T: %v", err, err)
	}
	var fields []string
	for _, f := range validation.Fields {
		fields = append(fields, f.Field)
	}
	return fields
}

// TestValidateEvent_Valid: um evento válido é aceito com os valores preservados.
func TestValidateEvent_Valid(t *testing.T) {
	got, err := service.ValidateEvent(validInput(), testNow)
	if err != nil {
		t.Fatalf("evento válido foi recusado: %v", err)
	}
	want := model.Event{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    12.5,
		CostUSD:     28.13,
		Timestamp:   time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC),
	}
	if got != want {
		t.Errorf("evento = %+v, esperado %+v", got, want)
	}
}

// TestValidateEvent_FieldRules: cada regra de campo aceita e recusa os valores certos.
func TestValidateEvent_FieldRules(t *testing.T) {
	tests := []struct {
		name      string
		change    func(*model.EventInput)
		wantField string // vazio = deve ser aceito
	}{
		{"event_id ausente", func(in *model.EventInput) { in.EventID = nil }, "event_id"},
		{"event_id não é UUID", func(in *model.EventInput) { in.EventID = "123" }, "event_id"},
		{"event_id sem hífens", func(in *model.EventInput) { in.EventID = "8f14e45fceea4c6aa1b23d4e5f6a7b8c" }, "event_id"},
		{"developer_id só com espaços", func(in *model.EventInput) { in.DeveloperID = "   " }, "developer_id"},
		{"developer_id longo demais", func(in *model.EventInput) { in.DeveloperID = strings.Repeat("a", 257) }, "developer_id"},
		{"tool desconhecida", func(in *model.EventInput) { in.Tool = "chatgpt" }, "tool"},
		{"tool copilot", func(in *model.EventInput) { in.Tool = "copilot" }, ""},
		{"tool bedrock", func(in *model.EventInput) { in.Tool = "bedrock" }, ""},
		{"quantity zero", func(in *model.EventInput) { in.Quantity = 0.0 }, "quantity"},
		{"quantity como texto", func(in *model.EventInput) { in.Quantity = "10" }, "quantity"},
		{"quantity gigante", func(in *model.EventInput) { in.Quantity = 1e300 }, "quantity"},
		{"quantity minúscula", func(in *model.EventInput) { in.Quantity = 1e-200 }, "quantity"},
		{"cost_usd minúsculo", func(in *model.EventInput) { in.CostUSD = 1e-200 }, "cost_usd"},
		{"cost_usd ausente", func(in *model.EventInput) { in.CostUSD = nil }, "cost_usd"},
		{"cost_usd zero é permitido", func(in *model.EventInput) { in.CostUSD = 0.0 }, ""},
		{"cost_usd negativo", func(in *model.EventInput) { in.CostUSD = -0.01 }, "cost_usd"},
		{"timestamp sem horário", func(in *model.EventInput) { in.Timestamp = "2026-12-15" }, "timestamp"},
		{"timestamp exatamente agora", func(in *model.EventInput) { in.Timestamp = "2026-12-20T12:00:00Z" }, ""},
		{"timestamp um segundo no futuro", func(in *model.EventInput) { in.Timestamp = "2026-12-20T12:00:01Z" }, "timestamp"},
		// 10h em Brasília são 13h em UTC: futuro, embora 10 < 12.
		{"timestamp futuro com fuso", func(in *model.EventInput) { in.Timestamp = "2026-12-20T10:00:00-03:00" }, "timestamp"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validInput()
			tt.change(&in)
			_, err := service.ValidateEvent(in, testNow)

			var want []string
			if tt.wantField != "" {
				want = []string{tt.wantField}
			}
			if got := fieldsOf(t, err); !reflect.DeepEqual(got, want) {
				t.Errorf("campos com erro = %v, esperado %v", got, want)
			}
		})
	}
}

// TestValidateEvent_ReturnsAllErrors: um evento vazio devolve o erro de todos os campos de uma vez.
func TestValidateEvent_ReturnsAllErrors(t *testing.T) {
	_, err := service.ValidateEvent(model.EventInput{}, testNow)
	want := []string{"event_id", "developer_id", "tool", "quantity", "cost_usd", "timestamp"}
	if got := fieldsOf(t, err); !reflect.DeepEqual(got, want) {
		t.Errorf("campos com erro = %v, esperado %v", got, want)
	}
}

// TestValidateEvent_Normalizes: o event_id vira minúsculo e a data vira UTC.
func TestValidateEvent_Normalizes(t *testing.T) {
	in := validInput()
	in.EventID = strings.ToUpper(in.EventID.(string))
	// Ainda é novembro em Brasília, mas já é dezembro em UTC.
	in.Timestamp = "2026-11-30T22:00:00-03:00"

	got, err := service.ValidateEvent(in, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got.EventID != "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c" {
		t.Errorf("event_id = %q, esperado em minúsculas", got.EventID)
	}
	if text := got.Timestamp.Format(time.RFC3339); text != "2026-12-01T01:00:00Z" {
		t.Errorf("timestamp = %s, esperado em UTC", text)
	}
}
