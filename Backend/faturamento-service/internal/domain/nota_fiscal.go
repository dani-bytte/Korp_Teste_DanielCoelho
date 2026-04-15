package domain

import "time"

type StatusNotaFiscal string

const (
	StatusNotaAberta  StatusNotaFiscal = "ABERTA"
	StatusNotaFechada StatusNotaFiscal = "FECHADA"
)

const (
	NotaFiscalItemCodigoProdutoMaxLength    = 50
	NotaFiscalItemDescricaoProdutoMaxLength = 255
)

type NotaFiscal struct {
	ID           string           `json:"id"`
	Numero       int64            `json:"numero"`
	Status       StatusNotaFiscal `json:"status"`
	ImpressaEm   *time.Time       `json:"impressa_em,omitempty"`
	CriadoEm     time.Time        `json:"criado_em"`
	AtualizadoEm time.Time        `json:"atualizado_em"`
}

type NotaFiscalItem struct {
	ID               string    `json:"id"`
	NotaFiscalID     string    `json:"nota_fiscal_id"`
	ProdutoID        string    `json:"produto_id"`
	CodigoProduto    string    `json:"codigo_produto"`
	DescricaoProduto string    `json:"descricao_produto"`
	Quantidade       int32     `json:"quantidade"`
	CriadoEm         time.Time `json:"criado_em"`
}

type NotaFiscalDetalhe struct {
	NotaFiscal NotaFiscal       `json:"notaFiscal"`
	Itens      []NotaFiscalItem `json:"itens"`
}

type NotaFiscalItemInput struct {
	ProdutoID        string `json:"produtoId"`
	CodigoProduto    string `json:"codigoProduto"`
	DescricaoProduto string `json:"descricaoProduto"`
	Quantidade       int32  `json:"quantidade"`
}

type BaixaEstoqueItem struct {
	ProdutoID  string `json:"produtoId"`
	Quantidade int32  `json:"quantidade"`
}

type CreateNotaFiscalInput struct {
	Itens []NotaFiscalItemInput `json:"itens"`
}

type AddItensNotaFiscalInput struct {
	Itens []NotaFiscalItemInput `json:"itens"`
}
