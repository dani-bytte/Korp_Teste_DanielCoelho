export interface Produto {
  id: string;
  codigo: string;
  descricao: string;
  saldo: number;
  criado_em: string;
  atualizado_em: string;
}

export interface CreateProdutoInput {
  codigo: string;
  descricao: string;
  saldo: number;
}
