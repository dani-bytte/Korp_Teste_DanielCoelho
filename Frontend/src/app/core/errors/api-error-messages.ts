import { ApiErrorCode } from '../../shared/models/api-error.model';

const FRIENDLY_API_ERROR_MESSAGES: Record<ApiErrorCode, string> = {
  VALIDATION_ERROR: 'Confira os campos obrigatorios e tente novamente.',
  INVALID_JSON: 'Nao foi possivel interpretar a requisicao enviada.',
  UNSUPPORTED_MEDIA_TYPE: 'Envie os dados no formato JSON (application/json).',
  PRODUTO_NOT_FOUND: 'Produto nao encontrado.',
  NOTA_NOT_FOUND: 'Nota fiscal nao encontrada.',
  NOTA_NAO_ABERTA: 'A nota fiscal precisa estar ABERTA para esta acao.',
  NOTA_SEM_ITENS: 'Adicione ao menos um item antes de continuar.',
  SALDO_INSUFICIENTE: 'Saldo insuficiente para concluir a operacao.',
  CODIGO_DUPLICADO: 'Ja existe um produto com este codigo.',
  STOCK_SERVICE_FAILURE: 'Falha temporaria no servico de estoque. Tente novamente em instantes.',
  RATE_LIMIT_EXCEEDED: 'Muitas requisicoes em pouco tempo. Aguarde alguns segundos.',
  INTERNAL_ERROR: 'Nao foi possivel concluir a operacao no momento. Tente novamente.',
};

export function getFriendlyApiErrorMessage(code: ApiErrorCode): string {
  return FRIENDLY_API_ERROR_MESSAGES[code];
}
