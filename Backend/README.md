# Backend - Desafio Korp

Backend em Go para emissao de notas fiscais com arquitetura em microsservicos.

## Visao geral

Foram implementados dois servicos independentes:

- `estoque-service`: cadastro de produtos e baixa de estoque;
- `faturamento-service`: criacao, consulta e impressao de notas fiscais.

O fluxo principal do desafio esta coberto de ponta a ponta:

1. a nota nasce com status `ABERTA`;
2. ao imprimir, o `faturamento-service` chama o `estoque-service`;
3. se a baixa de estoque conclui com sucesso, a nota passa para `FECHADA`;
4. se a baixa falha, a nota permanece `ABERTA`.

Ambos os servicos usam PostgreSQL, possuem tratamento padronizado de erro e seguem o mesmo bootstrap HTTP via `internal/server/router.go`.

## Arquitetura

```txt
Frontend (Angular)
   -> faturamento-service (Go)
        -> estoque-service (Go)
             -> PostgreSQL
```

Bases utilizadas:

- `estoque_db`
- `faturamento_db`

## Estrutura

```txt
Backend/
├── db/
│   ├── estoque/
│   └── faturamento/
├── estoque-service/
├── faturamento-service/
├── .env.example
├── Makefile
└── README.md
```

## Endpoints principais

### Estoque

- `GET /api/health`
- `POST /api/produtos`
- `GET /api/produtos`
- `GET /api/produtos/{id}`
- `PUT /api/produtos/{id}`
- `POST /api/estoque/baixar`

### Faturamento

- `GET /api/health`
- `POST /api/notas-fiscais`
- `GET /api/notas-fiscais`
- `GET /api/notas-fiscais/{id}`
- `POST /api/notas-fiscais/{id}/itens`
- `POST /api/notas-fiscais/{id}/imprimir`

## Regras de negocio

- produto exige `codigo`, `descricao` e `saldo >= 0`;
- `codigo` de produto e unico;
- nota so pode ser impressa se estiver `ABERTA`;
- nota sem itens nao pode ser impressa;
- a impressao concorrente da mesma nota e protegida com lock transacional (`FOR UPDATE`).

## Padrao de erro

As APIs retornam erros em formato consistente:

```json
{
  "code": "SALDO_INSUFICIENTE",
  "message": "Saldo insuficiente para imprimir a nota fiscal.",
  "requestId": "..."
}
```

Codigos mais relevantes:

- `VALIDATION_ERROR`
- `PRODUTO_NOT_FOUND`
- `NOTA_NOT_FOUND`
- `NOTA_NAO_ABERTA`
- `NOTA_SEM_ITENS`
- `SALDO_INSUFICIENTE`
- `STOCK_SERVICE_FAILURE`
- `INTERNAL_ERROR`

## Configuracao

Use `Backend/.env.example` como base para o arquivo `.env`.

Principais variaveis:

- `ESTOQUE_DB_DSN`
- `FATURAMENTO_DB_DSN`
- `ESTOQUE_SERVICE_BASE_URL`
- `STOCK_SERVICE_TIMEOUT`
- `ALLOWED_ORIGINS`
- `SIMULATE_STOCK_FAILURE`
- `RATE_LIMIT_REQUESTS`
- `RATE_LIMIT_WINDOW`
- `ERROR_RESPONSE_MIN_DURATION`

Defaults atuais priorizam simplicidade para o desafio:

```txt
RATE_LIMIT_REQUESTS=0
ERROR_RESPONSE_MIN_DURATION=0ms
```

Para demonstrar hardening, basta configurar valores acima de zero.

## Como rodar localmente

### Opcao 1: banco via Docker + servicos locais

Na pasta `infra/`:

```bash
docker compose up -d postgres
```

Na pasta `Backend/`:

```bash
make migrate-up
make run-estoque
make run-faturamento
```

Servicos:

- estoque: `http://localhost:8081/api`
- faturamento: `http://localhost:8082/api`


## Testes

Na pasta `Backend/`:

```bash
make test
```

Atalhos disponiveis:

```bash
make test-quick
make test-integration
make test-unit-estoque
make test-unit-faturamento
make test-api-estoque
make test-api-faturamento
```