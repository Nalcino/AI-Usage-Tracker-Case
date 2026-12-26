# AI Usage Tracker

Registra e consulta o consumo de ferramentas de IA (Devin, GitHub Copilot e Amazon Bedrock) por pessoa desenvolvedora. Além do que o case pede, traz um dashboard e uma visão administrativa de orçamento.

**API** em Go · **banco** DynamoDB, simulado pelo LocalStack · **tela** em Angular

| Consumo por pessoa | Administração |
|---|---|
| ![Tela de consumo da Ana Lima em dezembro de 2026, com o gasto, a cota, o calendário de uso e o consumo por ferramenta](docs/images/consumo.jpg) | ![Tela de administração com o consumo do time, o cadastro de pessoas e o orçamento de cada uma](docs/images/administracao.jpg) |

<sub>Dados fictícios, criados pelo seed.</sub>

## Como rodar

Só é preciso ter Docker com Compose:

```bash
docker compose up
```

Com tudo no ar, popule com dados de demonstração em outro terminal:

```bash
./scripts/seed.sh
```

Abra **http://localhost:4200** e consulte `dev-123` em **dezembro de 2026**. A visão administrativa fica em http://localhost:4200/admin.

| Serviço | Endereço |
|---|---|
| Frontend | http://localhost:4200 |
| API | http://localhost:8080 |
| LocalStack | http://localhost:4566 |

O seed cadastra 6 pessoas fictícias, 2 créditos e 259 eventos de julho a dezembro de 2026. Também envia 3 eventos inválidos (`400`) e 1 repetido (`409`). Os dados ficam só enquanto os containers existirem: `docker compose down` apaga tudo.

## Como testar

| Comando | O que roda | Precisa de |
|---|---|---|
| `make test-api` | Validação, cálculo do resumo e rotas HTTP | Go 1.27+ |
| `make test-integration` | Gravação e consultas no DynamoDB do LocalStack | Go 1.27+ e Docker |
| `make test-frontend` | Services, componentes e as duas páginas | Node 24 |

`make help` lista os demais comandos. O [CI](.github/workflows/ci.yml) roda todos os testes, valida o OpenAPI (`make lint-docs`) e também sobe o ambiente completo com o seed.

## Exemplos da API

A especificação completa está em [docs/openapi.yaml](docs/openapi.yaml).

**Registrar um evento** (`201`)

```bash
curl -i -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'
```

**Evento inválido** (`400`, com todos os erros)

```bash
curl -i -X POST http://localhost:8080/events \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8d","developer_id":"dev-123","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}'
```

```json
{"errors":[{"field":"tool","message":"deve ser um de: devin, copilot, bedrock"},{"field":"quantity","message":"deve ser maior que 0"}]}
```

**Consultar**

```bash
curl "http://localhost:8080/developers/dev-123/summary?month=2026-12"
curl "http://localhost:8080/developers/dev-123/events?limit=5"
curl "http://localhost:8080/health"
```

| Status | Quando |
|---|---|
| `400` | Evento ou parâmetro inválido |
| `404` | A pessoa não tem nenhum evento, ou não está cadastrada (rotas de administração) |
| `409` | Evento, crédito ou cadastro repetido |
| `413` | Corpo maior que 64 KB |
| `500` / `503` | Erro interno / DynamoDB inacessível no `/health` |

## Além do case: dashboard e administração

Os quatro endpoints pedidos continuam como na especificação. O restante é um complemento, em arquivos separados (`budget*.go` na API e `pages/admin-page` na tela).

| Rota | Uso |
|---|---|
| `GET /developers/{id}/dashboard?month=` | Orçamento, créditos e consumo por dia |
| `GET /developers/{id}/access?month=` | Diz se a pessoa ainda pode usar as ferramentas de IA |
| `GET /admin/developers?month=` | Consumo e orçamento de todo o time |
| `POST /admin/developers` | Cadastra uma pessoa com limite mensal |
| `PUT /admin/developers/{id}/limit` | Troca o limite mensal |
| `POST /admin/developers/{id}/credits` | Libera crédito extra em um mês |

- **Orçamento do mês = limite mensal + créditos do mês.** A tela avisa a partir de 80%.
- **Ao atingir a cota, o uso fica bloqueado.** `/access` responde `"allowed": false`, e as telas mostram o bloqueio. Adicionar crédito ou aumentar o limite libera na hora, e cada mês começa com uma cota nova.
- **O bloqueio acontece antes do uso, não no registro.** A ferramenta de IA consulta `/access` antes de atender. O `POST /events` continua aceitando eventos de quem está bloqueado, porque eles contam um uso que já aconteceu; recusá-los só esconderia o gasto.
- **Eventos de quem não está cadastrado continuam aceitos**, como o case define. A pessoa só não tem orçamento nem aparece na administração.
- **O crédito tem um `credit_id` gerado pela tela**, então repetir o envio não credita duas vezes.
- **Conteúdo ilustrativo:** as promoções da caixa de dicas são fictícias. A linha "Claude" na tabela é só visual, e a API continua aceitando apenas as três ferramentas do case.

## Arquitetura

```
Navegador ──> Frontend (nginx :4200) ──/api──> API (Go :8080) ──> DynamoDB (LocalStack :4566)
```

```
├── api/
│   ├── cmd/api/              # ponto de entrada: configuração e servidor
│   ├── internal/
│   │   ├── controller/       # HTTP: rotas, leitura do request, resposta e logs
│   │   ├── service/          # regras: validação e cálculo do resumo
│   │   ├── repository/       # acesso ao DynamoDB
│   │   └── model/            # dados e erros usados pelas camadas
│   └── tests/                # testes, separados por camada
├── frontend/
│   ├── src/app/              # models, services, components e pages
│   └── tests/
├── infra/localstack/         # criação da tabela
├── scripts/seed.sh
└── docs/                     # openapi.yaml e imagens deste README
```

O service não conhece HTTP nem DynamoDB. Ele depende da interface `Repository`, o que permite testar as regras e as rotas com um repositório em memória.

### Configuração da API

| Variável | Padrão | Uso |
|---|---|---|
| `PORT` | `8080` | Porta HTTP |
| `DYNAMODB_TABLE` | `usage-events` | Nome da tabela |
| `DYNAMODB_ENDPOINT` | vazio | Endpoint do DynamoDB; vazio usa a AWS real |
| `AWS_REGION` e credenciais | — | Variáveis padrão do SDK da AWS |

## Modelagem do DynamoDB

Uma tabela com quatro tipos de item. Os dois primeiros atendem ao case; os outros, à administração:

| Item | `pk` (partição) | `sk` (ordenação) |
|---|---|---|
| Evento | `DEV#<developer_id>` | `<timestamp em UTC>#<event_id>` |
| Controle de duplicidade | `EVENT#<event_id>` | `EVENT` |
| Cadastro | `DEVELOPERS` | `<developer_id>` |
| Crédito | `CREDIT#<developer_id>` | `<mês>#<credit_id>` |

**Por que essas chaves:** as consultas do case são sempre de uma pessoa, em ordem de data. Assim, cada uma é um único `Query`, sem `Scan` nem índice adicional.

| Consulta | Como é atendida |
|---|---|
| Gravar evento | `TransactWriteItems` com o evento e o item de controle |
| Listar do mais recente para o mais antigo | `Query` na `pk` com `ScanIndexForward=false` |
| Eventos do mês | `Query` na `pk` com `begins_with(sk, "2026-12-")` |

- **O `event_id` no fim da `sk`** evita que dois eventos da mesma pessoa no mesmo instante se sobrescrevam.
- **A data tem tamanho fixo** (sempre 9 casas decimais), porque a `sk` é ordenada como texto.
- **O item de controle existe** porque a chave do evento inclui pessoa e data. Sem ele, o mesmo `event_id` com outra data seria aceito. A transação grava os dois itens ou nenhum.
- **Os créditos ficam em outra partição** para não aparecerem na listagem de eventos.
- **Os cadastros dividem uma única partição**, o que permite listar o time com um `Query`. Serve para centenas de pessoas; para dezenas de milhares, eu a dividiria.

## Decisões

- **LocalStack fixado em `4.14.0`:** as versões a partir de março de 2026 exigem um token de conta, o que impediria o `docker compose up` sem passos manuais.
- **`net/http` sem framework:** desde o Go 1.22 ele já trata método e parâmetros na rota. As rotas são poucas.
- **Proxy no nginx em vez de CORS:** o navegador acessa tela e API pela mesma origem. Em desenvolvimento, o `ng serve` usa o `proxy.conf.json` para o mesmo efeito.
- **Meses e horários em UTC**, na API e na tela. Um evento de 30/11 às 22h em Brasília conta em dezembro.
- **Mês sem uso devolve `200` com zeros; `404` é só para quem nunca teve eventos.** São situações diferentes para quem consulta.
- **`limit` fora de 1 a 100 devolve `400`**, em vez de ser ajustado em silêncio.
- **`cost_usd` ausente é erro:** tratá-lo como zero esconderia um problema de quem envia.
- **Custos são somados sem arredondar** e arredondados para 2 casas só no resultado.
- **Limites extras:** `developer_id` de até 256 bytes e valores de até 1 trilhão, para que dados absurdos virem `400` e não erro do banco.
- **A lista da tela mostra eventos de todos os meses**, pois o endpoint pedido não filtra por mês. Isso está escrito na tela.
- **Camada `controller` e testes em pasta própria:** o usual em Go é `handler` e testes ao lado do código. Preferi a organização que uso no dia a dia. Em troca, os testes só acessam funções públicas, e por isso `ValidateEvent` e `Summarize` são exportadas.
- **Consumo diário em calendário, sem biblioteca de gráficos:** mostra o ritmo do mês com HTML e CSS. Usa tons de um só verde, e o valor também aparece por escrito, para não depender da cor.

**Diferenciais incluídos:** `409` para duplicados, paginação, logs em JSON com `request_id`, graceful shutdown, imagens multi-stage, CI, OpenAPI, Makefile e testes de integração.

## Limitações

- **Resumo calculado a cada consulta:** lê todos os eventos do mês. Com volume alto, eu manteria totais por pessoa e mês, atualizados na mesma transação da gravação.
- **Custos em `float64`:** suficiente aqui por causa do arredondamento final. Para cobrança, eu usaria decimal ou inteiros em frações de centavo.
- **Sem autenticação, inclusive na administração:** qualquer pessoa consulta dados, altera limites e libera créditos. É aceitável só em uma demonstração local.
- **A visão do time faz duas consultas por pessoa:** simples e suficiente para um time. Para muitas pessoas, usaria os totais mantidos na gravação.
- **O bloqueio depende de quem consulta `/access`:** o projeto não está ligado às ferramentas reais. Usos simultâneos também podem passar um pouco da cota, porque o custo só é conhecido depois.
- **O limite não tem histórico:** uma troca vale também para os meses passados.
- **Sem persistência local:** os dados somem com `docker compose down`.
- **Seletor de mês limitado aos últimos 24 meses** na tela; a API aceita qualquer mês.
- **Observabilidade só com logs:** faltam métricas e rastreamento.
- **OpenAPI mantido à mão:** o CI confere se o arquivo é válido, mas não se ele corresponde ao código.

## Como eu evoluiria para produção

Nada disto está implementado. Está na ordem em que eu faria:

1. **Login e perfis de acesso:** cada pessoa vê o próprio consumo, e só a administração altera limites e créditos.
2. **Histórico de alterações:** quem liberou cada crédito ou mudou um limite, quando e por quê.
3. **Bloqueio nas ferramentas reais:** um intermediário na frente delas consulta `/access` antes de cada uso.
4. **Coleta automática do consumo:** integração com as ferramentas, onde elas oferecerem esses dados, no lugar do envio manual. O `event_id` já permite reenviar sem contar duas vezes.
5. **Avisos de orçamento:** mensagem para a pessoa e para a coordenação aos 80% e aos 100%.
6. **Totais por pessoa e mês:** atualizados na gravação, para o dashboard e a visão do time não relerem todos os eventos.
7. **Métricas, rastreamento e alertas:** para perceber falhas antes de quem usa.

## Como usei IA

Usei o **Claude Code** na maior parte do desenvolvimento, porque tinha pouca experiência com Go e fazia um tempo que não tinha contato com Angular.

- **Como a IA participou:** trabalhei em desenvolvimento assistido. Discutimos a arquitetura e a modelagem, e ela escreveu a maior parte do código, dos testes e da documentação a partir das minhas definições. Eu testei, pedi ajustes e aprovei cada etapa.
- **O que eu defini:** a organização em camadas (`model`, `controller`, `service`, `repository`), os testes em pasta própria, a descrição em cada função e o fluxo de branches. Também foi minha a ideia de ir além do case com o dashboard, a visão administrativa, a caixa de dicas e o bloqueio por cota.
- **Exemplo de correção no processo:** um teste com um valor minúsculo (`1e-200`) mostrou que a API respondia `500` em vez de `400`. A validação foi corrigida e ganhou um teste.
