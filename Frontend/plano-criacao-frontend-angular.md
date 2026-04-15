# Plano de criacao do frontend Angular

## Objetivo

Construir o frontend Angular para o sistema de emissao de notas fiscais, integrando com os microsservicos de estoque e faturamento ja implementados no backend.

## Escopo inicial (MVP)

- Cadastro e listagem de produtos.
- Listagem de notas fiscais.
- Criacao de nota fiscal.
- Inclusao de itens em nota fiscal.
- Detalhe da nota fiscal.
- Impressao de nota fiscal com feedback visual.
- Tratamento de erros padronizados retornados pelo backend.

## Estrutura proposta

```txt
Frontend/
└── korp-notas-app/
    └── src/
        └── app/
            ├── core/
            │   ├── models/
            │   ├── services/
            │   ├── interceptors/
            │   └── config/
            ├── features/
            │   ├── produtos/
            │   │   ├── pages/
            │   │   ├── components/
            │   │   ├── services/
            │   │   └── models/
            │   └── notas-fiscais/
            │       ├── pages/
            │       ├── components/
            │       ├── services/
            │       └── models/
            └── shared/
                ├── components/
                ├── pipes/
                └── utils/
```

## Contratos de integracao com backend

### Estoque service

- `POST /api/produtos`
- `GET /api/produtos`
- `GET /api/produtos/{id}`
- `PUT /api/produtos/{id}`
- `POST /api/estoque/baixar` (uso interno do faturamento; nao usado direto na UI)

### Faturamento service

- `POST /api/notas-fiscais`
- `GET /api/notas-fiscais`
- `GET /api/notas-fiscais/{id}`
- `POST /api/notas-fiscais/{id}/itens`
- `POST /api/notas-fiscais/{id}/imprimir`

### Mapa de erros esperado no front

- `VALIDATION_ERROR`
- `INVALID_JSON`
- `UNSUPPORTED_MEDIA_TYPE`
- `PRODUTO_NOT_FOUND`
- `NOTA_NOT_FOUND`
- `NOTA_NAO_ABERTA`
- `NOTA_SEM_ITENS`
- `SALDO_INSUFICIENTE`
- `CODIGO_DUPLICADO`
- `STOCK_SERVICE_FAILURE`
- `RATE_LIMIT_EXCEEDED`
- `INTERNAL_ERROR`

## Plano de execucao por fases

### Fase 1 - Base do projeto

- Criar app Angular com componentes standalone e roteamento.
- Configurar ambientes (`environment.ts`) com URLs dos dois servicos.
- Definir layout base e navegacao principal.

### Fase 2 - Camada core

- Criar models compartilhados (`Produto`, `NotaFiscal`, `NotaFiscalItem`, `ApiError`).
- Criar servicos HTTP para estoque e faturamento.
- Criar interceptor para tratamento global de erros e exibicao de mensagens amigaveis.

### Fase 3 - Feature Produtos

- Tela de listagem de produtos.
- Tela/formulario de cadastro de produto.
- Validacoes de frontend alinhadas ao backend:
  - `codigo` obrigatorio e max 50.
  - `descricao` obrigatoria e max 255.
  - `saldo` obrigatorio e >= 0.
- Feedback de loading/sucesso/erro.

### Fase 4 - Feature Notas fiscais

- Tela de listagem de notas.
- Fluxo de criacao de nota.
- Inclusao de itens na nota.
- Tela de detalhe:
  - exibir numero, status e itens.
  - exibir botao de imprimir somente quando status for `ABERTA`.

### Fase 5 - Impressao e resiliencia

- Acionar endpoint de impressao.
- Mostrar estado de processamento durante impressao.
- Em sucesso: atualizar status para `FECHADA`.
- Em falha (`STOCK_SERVICE_FAILURE`, `SALDO_INSUFICIENTE`, etc.): manter nota aberta e mostrar mensagem clara.
- Permitir nova tentativa de impressao apos falha.

### Fase 6 - Qualidade e entrega

- Revisar UX responsiva (desktop e mobile).
- Revisar acessibilidade basica (labels, foco, feedback).
- Padronizar mensagens de erro.
- Validar build final do frontend.
- Preparar roteiro de demonstracao.

## Criterios de pronto (MVP)

- Produtos: cadastro + listagem funcionando ponta a ponta.
- Notas fiscais: criacao + itens + detalhe funcionando.
- Impressao: sucesso fecha nota; falha nao fecha nota.
- Mensagens de erro padronizadas e amigaveis.
- Fluxo completo validado com backend local.

## Ordem sugerida imediata

1. Criar projeto Angular e estrutura de pastas.
2. Implementar `core` (models, services, interceptor).
3. Implementar telas de produtos.
4. Implementar telas de notas fiscais.
5. Implementar impressao e tratamento de falhas.
6. Validar build e preparar demonstracao.
