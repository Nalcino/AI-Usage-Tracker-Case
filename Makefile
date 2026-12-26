.PHONY: help up down logs seed test test-api test-integration test-frontend lint-docs

help: ## Lista os comandos
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-18s %s\n", $$1, $$2}'

up: ## Constrói e sobe LocalStack, API e frontend
	docker compose up -d --build --wait

down: ## Derruba o ambiente (os dados são apagados)
	docker compose down

logs: ## Acompanha os logs da API
	docker compose logs -f api

seed: ## Envia os eventos de demonstração
	./scripts/seed.sh

test: test-api test-frontend ## Roda os testes unitários da API e do frontend

test-api: ## Testes unitários e de rotas da API (requer Go)
	cd api && go vet ./... && go test ./tests/...

test-integration: ## Testes do repositório com o LocalStack (requer Go)
	docker compose up -d --wait localstack
	cd api && go test -count=1 -tags=integration ./tests/repository

test-frontend: ## Testes do frontend (requer Node)
	cd frontend && npm ci --no-audit --no-fund && npm test -- --watch=false

lint-docs: ## Valida o docs/openapi.yaml (requer Node)
	npx --yes @redocly/cli@2.99.0 lint docs/openapi.yaml
