#!/usr/bin/env bash
# Inicia as três partes no mesmo container, nesta ordem: banco, API com os dados de
# demonstração e, só no fim, o nginx. Assim a página nunca abre vazia.
set -euo pipefail

export DYNAMODB_ENDPOINT=http://127.0.0.1:9000
export DYNAMODB_TABLE=usage-events
export AWS_REGION=us-east-1
# Credenciais fictícias: o DynamoDB Local não as confere, mas o SDK as exige.
export AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test

# Espera um endereço responder, por até 60 segundos.
# Uso: wait_for <opções do curl>
wait_for() {
  for _ in {1..120}; do
    curl -s -o /dev/null -m 2 "$@" && return 0
    sleep 0.5
  done
  echo "Sem resposta: $*" >&2
  return 1
}

# Cria a tabela com as mesmas chaves do infra/localstack/init-aws.sh, sem precisar do AWS CLI.
create_table() {
  curl -sf -o /dev/null "$DYNAMODB_ENDPOINT" \
    -H 'Content-Type: application/x-amz-json-1.0' \
    -H 'X-Amz-Target: DynamoDB_20120810.CreateTable' \
    -H 'Authorization: AWS4-HMAC-SHA256 Credential=test/20260101/us-east-1/dynamodb/aws4_request, SignedHeaders=host, Signature=0' \
    -d "{\"TableName\":\"$DYNAMODB_TABLE\",\"BillingMode\":\"PAY_PER_REQUEST\",
      \"AttributeDefinitions\":[{\"AttributeName\":\"pk\",\"AttributeType\":\"S\"},{\"AttributeName\":\"sk\",\"AttributeType\":\"S\"}],
      \"KeySchema\":[{\"AttributeName\":\"pk\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"sk\",\"KeyType\":\"RANGE\"}]}"
}

# Banco em memória: os dados voltam ao original sempre que o serviço reinicia.
(cd /opt/dynamodb && exec java -Xmx160m -Djava.library.path=./DynamoDBLocal_lib \
  -jar DynamoDBLocal.jar -inMemory -sharedDb -disableTelemetry -port 9000) &
wait_for "$DYNAMODB_ENDPOINT"
create_table

PORT=9001 api &
wait_for -f http://127.0.0.1:9001/health
API_URL=http://127.0.0.1:9001 bash /app/scripts/seed.sh | tail -n 1

sed "s/__PORT__/${PORT:-8080}/" /app/nginx.conf >/tmp/nginx.conf
nginx -c /tmp/nginx.conf -g 'daemon off;' &
echo "No ar na porta ${PORT:-8080}"

# Se qualquer parte cair, encerra o container para o Railway reiniciar tudo.
wait -n
exit 1
