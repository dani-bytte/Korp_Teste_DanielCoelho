export const API_ERROR_CODES = [
  'VALIDATION_ERROR',
  'INVALID_JSON',
  'UNSUPPORTED_MEDIA_TYPE',
  'PRODUTO_NOT_FOUND',
  'NOTA_NOT_FOUND',
  'NOTA_NAO_ABERTA',
  'NOTA_SEM_ITENS',
  'SALDO_INSUFICIENTE',
  'CODIGO_DUPLICADO',
  'STOCK_SERVICE_FAILURE',
  'RATE_LIMIT_EXCEEDED',
  'INTERNAL_ERROR',
] as const;

export type ApiErrorCode = (typeof API_ERROR_CODES)[number];

export interface ApiError {
  code: ApiErrorCode;
  message: string;
  requestId?: string;
}

export function isApiErrorCode(value: unknown): value is ApiErrorCode {
  return typeof value === 'string' && API_ERROR_CODES.includes(value as ApiErrorCode);
}
