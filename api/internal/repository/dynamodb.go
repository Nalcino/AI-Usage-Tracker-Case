// Package repository grava e consulta eventos no DynamoDB.
//
// Modelagem (uma tabela, dois tipos de item):
//
//	Evento:    pk = DEV#<developer_id>   sk = <timestamp UTC>#<event_id>
//	Controle:  pk = EVENT#<event_id>     sk = EVENT
//
// O item de controle existe só para garantir que um event_id não se repita.
package repository

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
)

const (
	controlSK = "EVENT"
	// Tamanho fixo (sempre 9 casas decimais): a sk é ordenada como texto, então
	// todas as datas precisam ter o mesmo formato para a ordem ser cronológica.
	sortableTime = "2006-01-02T15:04:05.000000000Z"
)

// eventItem é o formato do evento dentro da tabela.
type eventItem struct {
	PK          string    `dynamodbav:"pk"`
	SK          string    `dynamodbav:"sk"`
	EventID     string    `dynamodbav:"event_id"`
	DeveloperID string    `dynamodbav:"developer_id"`
	Tool        string    `dynamodbav:"tool"`
	Quantity    float64   `dynamodbav:"quantity"`
	CostUSD     float64   `dynamodbav:"cost_usd"`
	Timestamp   time.Time `dynamodbav:"timestamp"`
}

// DynamoDB é o repositório que guarda os eventos em uma tabela.
type DynamoDB struct {
	client *dynamodb.Client
	table  string
}

// NewDynamoDB cria o repositório para a tabela informada.
func NewDynamoDB(client *dynamodb.Client, table string) *DynamoDB {
	return &DynamoDB{client: client, table: table}
}

// Save grava o evento e o item de controle em uma transação: ou os dois são
// gravados, ou nenhum. A condição no controle barra um event_id repetido.
func (r *DynamoDB) Save(ctx context.Context, event model.Event) error {
	item, err := attributevalue.MarshalMap(eventItem{
		PK:          developerPK(event.DeveloperID),
		SK:          eventSK(event),
		EventID:     event.EventID,
		DeveloperID: event.DeveloperID,
		Tool:        event.Tool,
		Quantity:    event.Quantity,
		CostUSD:     event.CostUSD,
		Timestamp:   event.Timestamp,
	})
	if err != nil {
		return fmt.Errorf("converter evento: %w", err)
	}

	_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Put: &types.Put{
				TableName:           aws.String(r.table),
				Item:                key("EVENT#"+event.EventID, controlSK),
				ConditionExpression: aws.String("attribute_not_exists(pk)"),
			}},
			{Put: &types.Put{TableName: aws.String(r.table), Item: item}},
		},
	})
	if isDuplicate(err) {
		return model.ErrDuplicateEvent
	}
	if err != nil {
		return fmt.Errorf("gravar evento: %w", err)
	}
	return nil
}

// isDuplicate reconhece o event_id já gravado (ConditionalCheckFailed) e também
// dois envios simultâneos do mesmo event_id (TransactionConflict).
func isDuplicate(err error) bool {
	var canceled *types.TransactionCanceledException
	if !errors.As(err, &canceled) {
		return false
	}
	for _, reason := range canceled.CancellationReasons {
		switch aws.ToString(reason.Code) {
		case "ConditionalCheckFailed", "TransactionConflict":
			return true
		}
	}
	return false
}

// List busca um item a mais que o limite só para saber se existe outra página.
func (r *DynamoDB) List(ctx context.Context, developerID string, limit int, token string) (model.EventPage, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.table),
		KeyConditionExpression: aws.String("pk = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": text(developerPK(developerID)),
		},
		ScanIndexForward: aws.Bool(false), // do mais recente para o mais antigo
		Limit:            aws.Int32(int32(limit + 1)),
	}
	if token != "" {
		sk, err := decodeToken(token)
		if err != nil {
			return model.EventPage{}, err
		}
		input.ExclusiveStartKey = key(developerPK(developerID), sk)
	}

	output, err := r.client.Query(ctx, input)
	if err != nil {
		return model.EventPage{}, fmt.Errorf("listar eventos: %w", err)
	}
	events, err := toEvents(output.Items)
	if err != nil {
		return model.EventPage{}, err
	}

	page := model.EventPage{Items: events}
	if len(events) > limit {
		page.Items = events[:limit]
		page.NextToken = encodeToken(eventSK(events[limit-1]))
	}
	return page, nil
}

// ListByMonth usa o início da sk (AAAA-MM) para ler só os eventos do mês.
func (r *DynamoDB) ListByMonth(ctx context.Context, developerID, month string) ([]model.Event, error) {
	paginator := dynamodb.NewQueryPaginator(r.client, &dynamodb.QueryInput{
		TableName:              aws.String(r.table),
		KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :month)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":    text(developerPK(developerID)),
			":month": text(month + "-"),
		},
	})

	// Cada resposta do DynamoDB traz no máximo 1 MB. Sem percorrer todas as
	// páginas, o resumo de quem usa muito ficaria incompleto.
	var events []model.Event
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("consultar mês: %w", err)
		}
		pageEvents, err := toEvents(output.Items)
		if err != nil {
			return nil, err
		}
		events = append(events, pageEvents...)
	}
	return events, nil
}

// Ping confirma que a tabela existe e está acessível.
func (r *DynamoDB) Ping(ctx context.Context) error {
	_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(r.table)})
	if err != nil {
		return fmt.Errorf("acessar tabela %s: %w", r.table, err)
	}
	return nil
}

// developerPK monta a chave de partição de uma pessoa.
func developerPK(developerID string) string { return "DEV#" + developerID }

// eventSK monta a chave de ordenação: data primeiro, event_id para desempatar.
func eventSK(event model.Event) string {
	return event.Timestamp.UTC().Format(sortableTime) + "#" + event.EventID
}

// text converte uma string para o tipo de texto do DynamoDB.
func text(value string) types.AttributeValue {
	return &types.AttributeValueMemberS{Value: value}
}

// key monta a chave completa (pk + sk) de um item.
func key(pk, sk string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{"pk": text(pk), "sk": text(sk)}
}

// toEvents converte os itens da tabela em eventos do model.
func toEvents(items []map[string]types.AttributeValue) ([]model.Event, error) {
	var rows []eventItem
	if err := attributevalue.UnmarshalListOfMaps(items, &rows); err != nil {
		return nil, fmt.Errorf("ler eventos: %w", err)
	}
	events := make([]model.Event, len(rows))
	for i, row := range rows {
		events[i] = model.Event{
			EventID:     row.EventID,
			DeveloperID: row.DeveloperID,
			Tool:        row.Tool,
			Quantity:    row.Quantity,
			CostUSD:     row.CostUSD,
			Timestamp:   row.Timestamp,
		}
	}
	return events, nil
}

// O next_token é a sk do último evento entregue, em base64 para ir na URL.
// A pk não vai no token: ela sempre vem da rota.
func encodeToken(sk string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(sk))
}

// decodeToken recupera a sk do token e recusa os que a API não gerou.
func decodeToken(token string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", model.ErrInvalidToken
	}
	sk := string(raw)
	timestamp, _, found := strings.Cut(sk, "#")
	if _, err := time.Parse(sortableTime, timestamp); err != nil || !found {
		return "", model.ErrInvalidToken
	}
	return sk, nil
}
