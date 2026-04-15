package domain

import "time"

const (
	ProdutoCodigoMaxLength    = 50
	ProdutoDescricaoMaxLength = 255
)

type Produto struct {
	ID           string    `json:"id"`
	Codigo       string    `json:"codigo"`
	Descricao    string    `json:"descricao"`
	Saldo        int32     `json:"saldo"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

type UpsertProdutoInput struct {
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
	Saldo     int32  `json:"saldo"`
}

type BaixaEstoqueItem struct {
	ProdutoID  string `json:"produtoId"`
	Quantidade int32  `json:"quantidade"`
}

type BaixarEstoqueInput struct {
	Itens []BaixaEstoqueItem `json:"itens"`
}
