# Etapa 1: compila. Esta imagem tem o compilador Go e não vai para a final.
FROM golang:1.27-alpine AS build
WORKDIR /src
# Dependências em camada separada: só são baixadas de novo se go.mod/go.sum mudarem.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

# Etapa 2: só o binário, rodando com usuário sem privilégios.
FROM alpine:3.22
RUN apk add --no-cache ca-certificates && adduser -D -H app
COPY --from=build /api /usr/local/bin/api
USER app
EXPOSE 8080
ENTRYPOINT ["api"]
