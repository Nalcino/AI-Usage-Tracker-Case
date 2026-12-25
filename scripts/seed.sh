#!/usr/bin/env bash
# Popula a API com dados fictícios de demonstração, tudo via HTTP:
#   - 6 pessoas com limite mensal e 2 créditos extras
#   - eventos válidos de julho a dezembro de 2026 (seed-events.csv)
#   - 3 eventos inválidos (400) e 1 repetido (409)
#
# Os identificadores são fixos: rodar de novo não duplica nada, só recebe 409.
# Uso: ./scripts/seed.sh   (outra URL: API_URL=http://host:porta ./scripts/seed.sh)
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
FAILURES=0

# Envia um JSON e confere se o status recebido é um dos esperados.
# Uso: send "<status esperados>" <rota> "<descrição>" "<json>"
send() {
  local expected="$1" route="$2" description="$3" body="$4" response status
  response=$(curl -sS -m 10 -w '\n%{http_code}' -X POST "$API_URL$route" \
    -H 'Content-Type: application/json' -d "$body")
  status="${response##*$'\n'}"

  if [[ " $expected " == *" $status "* ]]; then
    echo "[$status] $description"
  else
    echo "[$status] $description  <-- esperado: $expected"
    FAILURES=$((FAILURES + 1))
  fi
  # Nos recusados de propósito, mostra a resposta para vermos os erros.
  if [[ "$expected" == "400" || "$expected" == "409" ]]; then
    echo "      ${response%$'\n'*}"
  fi
}

# Cadastra uma pessoa fictícia com seu limite mensal em dólares.
# Uso: developer <id> <nome> <limite>
developer() {
  send "201 409" /admin/developers "$1 $2, limite \$$3" \
    "{\"developer_id\":\"$1\",\"name\":\"$2\",\"monthly_limit_usd\":$3}"
}

# Libera um crédito extra para uma pessoa em um mês.
# Uso: credit <número> <id> <mês> <valor> <motivo>
credit() {
  local id
  id=$(printf '00000000-0000-4000-9000-%012d' "$1")
  send "201 409" "/admin/developers/$2/credits" "$2 +\$$4 em $3" \
    "{\"credit_id\":\"$id\",\"month\":\"$3\",\"amount_usd\":$4,\"reason\":\"$5\"}"
}

# Envia um evento por linha do CSV. O número da linha vira o event_id.
events() {
  local id line=0 developer_id tool quantity cost timestamp
  while IFS=, read -r developer_id tool quantity cost timestamp; do
    line=$((line + 1))
    id=$(printf '00000000-0000-4000-8000-%012d' "$line")
    send "201 409" /events "$developer_id $tool $timestamp" \
      "{\"event_id\":\"$id\",\"developer_id\":\"$developer_id\",\"tool\":\"$tool\",\"quantity\":$quantity,\"cost_usd\":$cost,\"timestamp\":\"$timestamp\"}"
  done < <(tail -n +2 "$(dirname "$0")/seed-events.csv")
}

if ! curl -sf -m 10 "$API_URL/health" >/dev/null; then
  echo "A API não respondeu em $API_URL. Suba o ambiente com: docker compose up" >&2
  exit 1
fi

echo "== Pessoas (nomes fictícios) e limites"
developer dev-123 "Ana Lima" 120
developer dev-234 "Diego Rocha" 60
developer dev-456 "Bruno Costa" 100
developer dev-567 "Elisa Prado" 200
developer dev-789 "Carla Mendes" 150
developer dev-890 "Fábio Nunes" 80

echo
echo "== Créditos extras"
credit 1 dev-123 2026-12 50 "Migração de projeto"
credit 2 dev-567 2026-11 40 "Prova de conceito"

echo
echo "== Eventos válidos (julho a dezembro de 2026)"
events

echo
echo "== Eventos inválidos (a API deve recusar com 400)"
send 400 /events "ferramenta desconhecida e quantidade zero" \
  '{"event_id":"00000000-0000-4000-8000-000000000101","developer_id":"dev-123","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}'
send 400 /events "data no futuro e custo negativo" \
  '{"event_id":"00000000-0000-4000-8000-000000000102","developer_id":"dev-123","tool":"devin","quantity":1,"cost_usd":-5,"timestamp":"2099-01-01T00:00:00Z"}'
send 400 /events "UUID inválido e campos ausentes" \
  '{"event_id":"nao-e-uuid","tool":"copilot","quantity":"dez"}'

echo
echo "== Evento repetido (a API deve recusar com 409)"
send 409 /events "mesmo event_id do primeiro evento" \
  '{"event_id":"00000000-0000-4000-8000-000000000001","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'

echo
if ((FAILURES > 0)); then
  echo "$FAILURES resposta(s) fora do esperado." >&2
  exit 1
fi
echo "Pronto! Abra http://localhost:4200 e consulte dev-123 em dezembro de 2026."
