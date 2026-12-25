#!/bin/bash
# Executado pelo LocalStack quando ele termina de subir (pasta ready.d).
# Cria a tabela de eventos. Pode rodar mais de uma vez sem erro.
set -euo pipefail

TABLE_NAME="${DYNAMODB_TABLE:-usage-events}"

if awslocal dynamodb describe-table --table-name "$TABLE_NAME" >/dev/null 2>&1; then
  echo "Tabela $TABLE_NAME já existe"
  exit 0
fi

# pk (partição): de quem é o item. sk (ordenação): quando aconteceu.
# Só os atributos usados como chave são declarados; o resto é livre no DynamoDB.
awslocal dynamodb create-table \
  --table-name "$TABLE_NAME" \
  --attribute-definitions \
    AttributeName=pk,AttributeType=S \
    AttributeName=sk,AttributeType=S \
  --key-schema \
    AttributeName=pk,KeyType=HASH \
    AttributeName=sk,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST >/dev/null

awslocal dynamodb wait table-exists --table-name "$TABLE_NAME"
echo "Tabela $TABLE_NAME criada"
