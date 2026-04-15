import { HttpErrorResponse } from '@angular/common/http';

import { ApiError, ApiErrorCode, isApiErrorCode } from '../../shared/models/api-error.model';
import { getFriendlyApiErrorMessage } from './api-error-messages';

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function parseCode(value: unknown): ApiErrorCode {
  if (isApiErrorCode(value)) {
    return value;
  }

  return 'INTERNAL_ERROR';
}

export function normalizeApiError(error: HttpErrorResponse): ApiError {
  if (error.status === 0) {
    return {
      code: 'INTERNAL_ERROR',
      message: 'Nao foi possivel conectar ao backend. Verifique se os servicos locais estao ativos.',
    };
  }

  if (isRecord(error.error)) {
    const code = parseCode(error.error['code']);
    const requestId = error.error['requestId'];

    return {
      code,
      message: getFriendlyApiErrorMessage(code),
      requestId: typeof requestId === 'string' && requestId.length > 0 ? requestId : undefined,
    };
  }

  return {
    code: 'INTERNAL_ERROR',
    message: getFriendlyApiErrorMessage('INTERNAL_ERROR'),
  };
}
