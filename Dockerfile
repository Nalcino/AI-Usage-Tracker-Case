# Imagem única para o Railway: nginx (tela) + API + DynamoDB Local.
# Só existe nesta branch. No case, cada parte é um container do docker-compose.yml.

# Etapa 1: compila a API.
FROM golang:1.27-alpine AS api
WORKDIR /src
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

# Etapa 2: compila a tela.
FROM node:24-alpine AS frontend
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# Etapa 3: DynamoDB oficial para uso local, bem mais leve que o LocalStack.
FROM amazon/dynamodb-local:3.3.2 AS dynamodb

# Etapa 4: junta tudo em uma imagem com Java (para o DynamoDB) e nginx.
FROM eclipse-temurin:21-jre
RUN apt-get update \
  && apt-get install -y --no-install-recommends nginx-light curl \
  && rm -rf /var/lib/apt/lists/* \
  && useradd --system app
COPY --from=dynamodb /home/dynamodblocal /opt/dynamodb
COPY --from=api /api /usr/local/bin/api
COPY --from=frontend /src/dist/frontend/browser /srv/www
COPY scripts/ /app/scripts/
COPY deploy/nginx.conf deploy/start.sh /app/
RUN chmod -R a+rX /opt/dynamodb /srv/www /app
USER app
CMD ["bash", "/app/start.sh"]
