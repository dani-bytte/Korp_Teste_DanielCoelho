# Korp - Desafio de Emissao de Notas Fiscais

Projeto full stack para cadastro de produtos, controle de estoque e emissao de notas fiscais.

## Visao geral

O repositorio esta organizado em tres partes:

- `Frontend/`: aplicacao Angular para operacao do fluxo;
- `Backend/`: microsservicos em Go para estoque e faturamento;
- `infra/`: Docker Compose e inicializacao do PostgreSQL.

## Arquitetura

```txt
Frontend (Angular)
   -> faturamento-service (Go)
        -> estoque-service (Go)
             -> PostgreSQL
```

Fluxo principal:

1. cadastrar produtos;
2. criar uma nota fiscal;
3. adicionar itens na nota;
4. imprimir a nota;
5. ao imprimir, o faturamento solicita a baixa no estoque;
6. se a baixa concluir, a nota fecha; se falhar, a nota continua aberta.

## Tecnologias

- Angular 21
- Go
- PostgreSQL 18
- Docker Compose
- Bun como gerenciador do frontend

## Estrutura do projeto

```txt
.
├── Backend/
│   ├── db/
│   ├── estoque-service/
│   ├── faturamento-service/
│   ├── .env.example
│   └── Makefile
├── Frontend/
│   ├── src/
│   ├── public/
│   ├── angular.json
│   └── package.json
└── infra/
    ├── docker-compose.yml
    └── postgres/
```

## Funcionalidades

### Frontend

- lista e cadastro de produtos;
- lista de notas fiscais;
- criacao de nota fiscal;
- visualizacao de detalhes da nota;
- inclusao de itens;
- impressao da nota com tratamento de erro vindo da API.

### Backend

- `estoque-service`
  - cadastro, consulta e atualizacao de produtos;
  - baixa de estoque por requisicao interna;
- `faturamento-service`
  - criacao e consulta de notas fiscais;
  - inclusao de itens;
  - impressao com integracao entre servicos.

## Pre-requisitos

- Docker e Docker Compose
- Go instalado localmente caso queira rodar os servicos fora do container
- Bun instalado para rodar o frontend localmente

## Como rodar o projeto

### 1. Subir a infraestrutura

Na pasta `infra/`:

```bash
docker compose up -d postgres
```

### 2. Configurar o backend

Na pasta `Backend/`, use o `.env.example` como base para o arquivo `.env`.

Depois execute:

```bash
make migrate-up
```

### 3. Subir os servicos backend

Ainda em `Backend/`, em dois terminais:

```bash
make run-estoque
make run-faturamento
```

APIs disponiveis em:

- `http://localhost:8081/api`
- `http://localhost:8082/api`

### 4. Subir o frontend

Na pasta `Frontend/`:

```bash
bun install
bun run start
```

Aplicacao disponivel em:

- `http://localhost:4200`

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

## Testes

### Backend

Na pasta `Backend/`:

```bash
make test
```

### Frontend

Na pasta `Frontend/`:

```bash
bun run test
```

## Observacoes

- o frontend usa `http://localhost:8081/api` e `http://localhost:8082/api` por padrao;
- `ALLOWED_ORIGINS` no backend esta configurado para `http://localhost:4200`;
- a variavel `SIMULATE_STOCK_FAILURE=true` pode ser usada para demonstrar o comportamento de falha na impressao da nota.

## Referencias

- detalhes do backend: `Backend/README.md`
