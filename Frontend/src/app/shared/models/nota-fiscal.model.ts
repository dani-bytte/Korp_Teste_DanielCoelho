export type NotaFiscalStatus = 'ABERTA' | 'FECHADA';

export interface NotaFiscal {
  id: string;
  numero: number;
  status: NotaFiscalStatus;
  impressa_em?: string;
  criado_em: string;
  atualizado_em: string;
}

export interface NotaFiscalItem {
  id: string;
  nota_fiscal_id: string;
  produto_id: string;
  codigo_produto: string;
  descricao_produto: string;
  quantidade: number;
  criado_em: string;
}

export interface NotaFiscalDetalhe {
  notaFiscal: NotaFiscal;
  itens: NotaFiscalItem[];
}

export interface NotaFiscalItemInput {
  produtoId: string;
  codigoProduto: string;
  descricaoProduto: string;
  quantidade: number;
}

export interface CreateNotaFiscalInput {
  itens: NotaFiscalItemInput[];
}

export interface AddItensNotaFiscalInput {
  itens: NotaFiscalItemInput[];
}
