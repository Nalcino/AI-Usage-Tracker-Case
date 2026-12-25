//go:build integration

// Testes contra o DynamoDB do LocalStack. Rodam com:
//
//	docker compose up -d localstack
//	go test -tags=integration ./tests/repository
package repository_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/repository"
)

// newTestRepo cria uma tabela só para o teste e a apaga no final.
func newTestRepo(t *testing.T) *repository.DynamoDB {
	t.Helper()
	endpoint := os.Getenv("DYNAMODB_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:4566"
	}
	client := dynamodb.New(dynamodb.Options{
		BaseEndpoint: aws.String(endpoint),
		Region:       "us-east-1",
		Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return aws.Credentials{AccessKeyID: "test", SecretAccessKey: "test"}, nil
		}),
	})

	ctx := context.Background()
	table := "test-" + uuid.NewString()
	_, err := client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName:   aws.String(table),
		BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("pk"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("sk"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("pk"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("sk"), KeyType: types.KeyTypeRange},
		},
	})
	if err != nil {
		t.Fatalf("criar tabela de teste (o LocalStack está no ar?): %v", err)
	}
	t.Cleanup(func() {
		_, _ = client.DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: aws.String(table)})
	})
	return repository.NewDynamoDB(client, table)
}

// newEvent cria um evento com event_id novo para a pessoa e a data informadas.
func newEvent(developerID, timestamp string) model.Event {
	parsed, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		panic(err)
	}
	return model.Event{
		EventID: uuid.NewString(), DeveloperID: developerID, Tool: "devin",
		Quantity: 1.5, CostUSD: 0.01, Timestamp: parsed,
	}
}

// save grava os eventos e interrompe o teste se algum falhar.
func save(t *testing.T, repo *repository.DynamoDB, events ...model.Event) {
	t.Helper()
	for _, event := range events {
		if err := repo.Save(context.Background(), event); err != nil {
			t.Fatalf("gravar: %v", err)
		}
	}
}

// TestList_NewestFirstAcrossPages: a listagem mantém a ordem ao passar de uma página para outra.
func TestList_NewestFirstAcrossPages(t *testing.T) {
	repo := newTestRepo(t)
	// Gravados fora de ordem. O par .5s / sem fração confere o formato fixo da sk.
	first := newEvent("dev-1", "2026-12-15T10:30:00.5Z")
	second := newEvent("dev-1", "2026-12-15T10:30:00Z")
	third := newEvent("dev-1", "2026-11-01T00:00:00Z")
	save(t, repo, second, third, first, newEvent("dev-2", "2026-12-16T00:00:00Z"))

	page1, err := repo.List(context.Background(), "dev-1", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(page1.Items) != 2 || page1.Items[0] != first || page1.Items[1] != second || page1.NextToken == "" {
		t.Fatalf("página 1 = %+v", page1)
	}
	page2, err := repo.List(context.Background(), "dev-1", 2, page1.NextToken)
	if err != nil {
		t.Fatal(err)
	}
	if len(page2.Items) != 1 || page2.Items[0] != third || page2.NextToken != "" {
		t.Fatalf("página 2 = %+v", page2)
	}
	if _, err := repo.List(context.Background(), "dev-1", 2, "abc"); !errors.Is(err, model.ErrInvalidToken) {
		t.Errorf("token inválido: erro = %v", err)
	}
}

// TestListByMonth_Boundaries: o mês inclui o primeiro e o último instante, e nada dos meses vizinhos.
func TestListByMonth_Boundaries(t *testing.T) {
	repo := newTestRepo(t)
	start := newEvent("dev-1", "2026-12-01T00:00:00Z")
	end := newEvent("dev-1", "2026-12-31T23:59:59.999Z")
	save(t, repo, start, end,
		newEvent("dev-1", "2026-11-30T23:59:59Z"),
		newEvent("dev-1", "2027-01-01T00:00:00Z"),
		newEvent("dev-2", "2026-12-10T00:00:00Z"))

	got, err := repo.ListByMonth(context.Background(), "dev-1", "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != start || got[1] != end {
		t.Errorf("eventos de dezembro = %+v", got)
	}
}

// TestListByMonth_ReadsAllDynamoPages: o resumo lê todos os eventos mesmo quando passam de 1 MB.
func TestListByMonth_ReadsAllDynamoPages(t *testing.T) {
	repo := newTestRepo(t)
	// Itens de ~100 KB: juntos passam de 1 MB, o limite de cada resposta.
	const total = 12
	for i := range total {
		event := newEvent("dev-1", fmt.Sprintf("2026-12-10T10:00:%02dZ", i))
		event.Tool = strings.Repeat("x", 100_000)
		save(t, repo, event)
	}
	got, err := repo.ListByMonth(context.Background(), "dev-1", "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != total {
		t.Errorf("eventos = %d, esperado %d", len(got), total)
	}
}

// TestSave_RejectsDuplicate: um event_id repetido é recusado mesmo com outra pessoa e outra data.
func TestSave_RejectsDuplicate(t *testing.T) {
	repo := newTestRepo(t)
	original := newEvent("dev-1", "2026-12-10T10:00:00Z")
	save(t, repo, original)

	// Mesmo event_id, mas com outra pessoa e outra data.
	copied := newEvent("dev-2", "2026-12-11T10:00:00Z")
	copied.EventID = original.EventID
	if err := repo.Save(context.Background(), copied); !errors.Is(err, model.ErrDuplicateEvent) {
		t.Fatalf("erro = %v, esperado ErrDuplicateEvent", err)
	}
	page, err := repo.List(context.Background(), "dev-2", 10, "")
	if err != nil || len(page.Items) != 0 {
		t.Errorf("o duplicado foi gravado: %+v (erro %v)", page.Items, err)
	}
}

// TestSave_ConcurrentDuplicates: entre envios simultâneos do mesmo evento, só um é gravado.
func TestSave_ConcurrentDuplicates(t *testing.T) {
	repo := newTestRepo(t)
	event := newEvent("dev-1", "2026-12-10T10:00:00Z")

	const senders = 10
	results := make([]error, senders)
	var wg sync.WaitGroup
	for i := range senders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = repo.Save(context.Background(), event)
		}()
	}
	wg.Wait()

	saved := 0
	for _, err := range results {
		if err == nil {
			saved++
		} else if !errors.Is(err, model.ErrDuplicateEvent) {
			t.Errorf("erro inesperado: %v", err)
		}
	}
	if saved != 1 {
		t.Errorf("gravações com sucesso = %d, esperado 1", saved)
	}
}
