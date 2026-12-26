package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
)

// developersPK reúne todos os cadastros em uma partição, para listá-los com um Query.
const developersPK = "DEVELOPERS"

// developerItem é o formato do cadastro dentro da tabela.
type developerItem struct {
	PK              string  `dynamodbav:"pk"`
	SK              string  `dynamodbav:"sk"`
	Name            string  `dynamodbav:"name"`
	MonthlyLimitUSD float64 `dynamodbav:"monthly_limit_usd"`
}

// toModel converte o item da tabela no cadastro do model.
func (i developerItem) toModel() model.Developer {
	return model.Developer{DeveloperID: i.SK, Name: i.Name, MonthlyLimitUSD: i.MonthlyLimitUSD}
}

// creditItem é o formato do crédito dentro da tabela.
type creditItem struct {
	PK          string    `dynamodbav:"pk"`
	SK          string    `dynamodbav:"sk"`
	CreditID    string    `dynamodbav:"credit_id"`
	DeveloperID string    `dynamodbav:"developer_id"`
	Month       string    `dynamodbav:"month"`
	AmountUSD   float64   `dynamodbav:"amount_usd"`
	Reason      string    `dynamodbav:"reason"`
	CreatedAt   time.Time `dynamodbav:"created_at"`
}

// CreateDeveloper grava o cadastro, sem substituir um que já exista.
func (r *DynamoDB) CreateDeveloper(ctx context.Context, developer model.Developer) error {
	created, err := r.putIfNew(ctx, developerItem{
		PK:              developersPK,
		SK:              developer.DeveloperID,
		Name:            developer.Name,
		MonthlyLimitUSD: developer.MonthlyLimitUSD,
	})
	if err != nil {
		return fmt.Errorf("cadastrar pessoa: %w", err)
	}
	if !created {
		return model.ErrDeveloperExists
	}
	return nil
}

// GetDeveloper busca um cadastro pela chave completa.
func (r *DynamoDB) GetDeveloper(ctx context.Context, developerID string) (model.Developer, error) {
	output, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.table),
		Key:       key(developersPK, developerID),
	})
	if err != nil {
		return model.Developer{}, fmt.Errorf("buscar pessoa: %w", err)
	}
	if output.Item == nil {
		return model.Developer{}, model.ErrDeveloperNotRegistered
	}
	return toDeveloper(output.Item)
}

// ListDevelopers lista os cadastros, em ordem de developer_id.
func (r *DynamoDB) ListDevelopers(ctx context.Context) ([]model.Developer, error) {
	var items []developerItem
	if err := r.queryAll(ctx, developersPK, "", &items); err != nil {
		return nil, fmt.Errorf("listar pessoas: %w", err)
	}
	developers := make([]model.Developer, len(items))
	for i, item := range items {
		developers[i] = item.toModel()
	}
	return developers, nil
}

// UpdateLimit troca só o limite. A condição impede criar um cadastro sem nome.
func (r *DynamoDB) UpdateLimit(ctx context.Context, developerID string, limit float64) (model.Developer, error) {
	value, err := attributevalue.Marshal(limit)
	if err != nil {
		return model.Developer{}, fmt.Errorf("converter limite: %w", err)
	}
	output, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(r.table),
		Key:                       key(developersPK, developerID),
		UpdateExpression:          aws.String("SET monthly_limit_usd = :limit"),
		ConditionExpression:       aws.String("attribute_exists(pk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":limit": value},
		ReturnValues:              types.ReturnValueAllNew,
	})
	if isConditionFailed(err) {
		return model.Developer{}, model.ErrDeveloperNotRegistered
	}
	if err != nil {
		return model.Developer{}, fmt.Errorf("alterar limite: %w", err)
	}
	return toDeveloper(output.Attributes)
}

// SaveCredit grava o crédito. O credit_id na chave impede lançá-lo duas vezes.
func (r *DynamoDB) SaveCredit(ctx context.Context, credit model.Credit) error {
	created, err := r.putIfNew(ctx, creditItem{
		PK:          creditPK(credit.DeveloperID),
		SK:          credit.Month + "#" + credit.CreditID,
		CreditID:    credit.CreditID,
		DeveloperID: credit.DeveloperID,
		Month:       credit.Month,
		AmountUSD:   credit.AmountUSD,
		Reason:      credit.Reason,
		CreatedAt:   credit.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("gravar crédito: %w", err)
	}
	if !created {
		return model.ErrDuplicateCredit
	}
	return nil
}

// ListCredits lê só os créditos do mês, pelo início da sk.
func (r *DynamoDB) ListCredits(ctx context.Context, developerID, month string) ([]model.Credit, error) {
	var items []creditItem
	if err := r.queryAll(ctx, creditPK(developerID), month+"#", &items); err != nil {
		return nil, fmt.Errorf("listar créditos: %w", err)
	}
	credits := make([]model.Credit, len(items))
	for i, item := range items {
		credits[i] = model.Credit{
			CreditID:    item.CreditID,
			DeveloperID: item.DeveloperID,
			Month:       item.Month,
			AmountUSD:   item.AmountUSD,
			Reason:      item.Reason,
			CreatedAt:   item.CreatedAt,
		}
	}
	return credits, nil
}

// putIfNew grava o item só se a chave estiver livre; devolve false se já existia.
func (r *DynamoDB) putIfNew(ctx context.Context, item any) (bool, error) {
	attributes, err := attributevalue.MarshalMap(item)
	if err != nil {
		return false, err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.table),
		Item:                attributes,
		ConditionExpression: aws.String("attribute_not_exists(pk)"),
	})
	if isConditionFailed(err) {
		return false, nil
	}
	return err == nil, err
}

// creditPK monta a chave de partição dos créditos de uma pessoa. É separada da
// partição de eventos para que os créditos não apareçam na listagem de eventos.
func creditPK(developerID string) string { return "CREDIT#" + developerID }

// isConditionFailed indica que a condição da gravação não foi atendida.
func isConditionFailed(err error) bool {
	var failed *types.ConditionalCheckFailedException
	return errors.As(err, &failed)
}

// toDeveloper converte os atributos devolvidos pelo banco em um cadastro.
func toDeveloper(attributes map[string]types.AttributeValue) (model.Developer, error) {
	var item developerItem
	if err := attributevalue.UnmarshalMap(attributes, &item); err != nil {
		return model.Developer{}, fmt.Errorf("ler cadastro: %w", err)
	}
	return item.toModel(), nil
}
