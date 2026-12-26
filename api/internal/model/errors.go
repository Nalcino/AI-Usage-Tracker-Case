package model

import (
	"errors"
	"strings"
)

var (
	// ErrDuplicateEvent indica que o event_id já foi registrado.
	ErrDuplicateEvent = errors.New("event_id já registrado")
	// ErrDeveloperNotFound indica que a pessoa não tem nenhum evento.
	ErrDeveloperNotFound = errors.New("developer sem eventos registrados")
	// ErrDeveloperNotRegistered indica que a pessoa não foi cadastrada.
	ErrDeveloperNotRegistered = errors.New("pessoa não cadastrada")
	// ErrDeveloperExists indica que o developer_id já tem cadastro.
	ErrDeveloperExists = errors.New("pessoa já cadastrada")
	// ErrDuplicateCredit indica que o credit_id já foi lançado.
	ErrDuplicateCredit = errors.New("credit_id já registrado")
	// ErrInvalidToken indica um next_token que não foi gerado pela API.
	ErrInvalidToken = errors.New("next_token inválido")
)

// FieldError descreve o problema de um campo.
type FieldError struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// ValidationError reúne todos os problemas encontrados em um request.
type ValidationError struct {
	Fields []FieldError
}

// Error junta os problemas em um texto, usado nos logs.
func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = f.Field + ": " + f.Message
	}
	return "validação falhou: " + strings.Join(parts, "; ")
}
