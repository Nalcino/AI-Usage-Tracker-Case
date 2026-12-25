//go:build integration

package repository_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
)

// TestDevelopers: cadastra, recusa repetido, troca o limite e lista em ordem.
func TestDevelopers(t *testing.T) {
	repo, ctx := newTestRepo(t), context.Background()
	ana := model.Developer{DeveloperID: "dev-1", Name: "Ana Lima", MonthlyLimitUSD: 80}
	bruno := model.Developer{DeveloperID: "dev-2", Name: "Bruno Costa", MonthlyLimitUSD: 50}

	for _, developer := range []model.Developer{bruno, ana} {
		if err := repo.CreateDeveloper(ctx, developer); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.CreateDeveloper(ctx, model.Developer{DeveloperID: "dev-1", Name: "Outra"}); !errors.Is(err, model.ErrDeveloperExists) {
		t.Errorf("cadastro repetido: erro = %v", err)
	}

	ana.MonthlyLimitUSD = 120.5
	if got, err := repo.UpdateLimit(ctx, "dev-1", 120.5); err != nil || got != ana {
		t.Errorf("novo limite = %+v (erro %v), esperado %+v", got, err, ana)
	}
	if _, err := repo.UpdateLimit(ctx, "ninguem", 1); !errors.Is(err, model.ErrDeveloperNotRegistered) {
		t.Errorf("limite de desconhecido: erro = %v", err)
	}
	if _, err := repo.GetDeveloper(ctx, "ninguem"); !errors.Is(err, model.ErrDeveloperNotRegistered) {
		t.Errorf("busca de desconhecido: erro = %v", err)
	}

	got, err := repo.ListDevelopers(ctx)
	if want := []model.Developer{ana, bruno}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("lista = %+v (erro %v), esperado %+v", got, err, want)
	}
}

// TestCredits: filtra por mês, recusa repetido e não se mistura com os eventos.
func TestCredits(t *testing.T) {
	repo, ctx := newTestRepo(t), context.Background()
	december := model.Credit{
		CreditID: "11111111-1111-4111-8111-111111111111", DeveloperID: "dev-1", Month: "2026-12",
		AmountUSD: 50, Reason: "projeto novo", CreatedAt: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC),
	}
	november := december
	november.CreditID, november.Month = "22222222-2222-4222-8222-222222222222", "2026-11"

	for _, credit := range []model.Credit{december, november} {
		if err := repo.SaveCredit(ctx, credit); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.SaveCredit(ctx, december); !errors.Is(err, model.ErrDuplicateCredit) {
		t.Errorf("crédito repetido: erro = %v", err)
	}

	got, err := repo.ListCredits(ctx, "dev-1", "2026-12")
	if err != nil || len(got) != 1 || got[0] != december {
		t.Errorf("créditos = %+v (erro %v), esperado %+v", got, err, december)
	}
	if page, err := repo.List(ctx, "dev-1", 10, ""); err != nil || len(page.Items) != 0 {
		t.Errorf("créditos apareceram como eventos: %+v (erro %v)", page.Items, err)
	}
}
