import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { catchError, throwError } from 'rxjs';

import { getFriendlyApiErrorMessage } from '../errors/api-error-messages';
import { normalizeApiError } from '../errors/normalize-api-error';
import { ApiError } from '../../shared/models/api-error.model';

export const apiErrorInterceptor: HttpInterceptorFn = (req, next) => {
  return next(req).pipe(
    catchError((error: unknown) => {
      if (error instanceof HttpErrorResponse) {
        return throwError(() => normalizeApiError(error));
      }

      const fallbackError: ApiError = {
        code: 'INTERNAL_ERROR',
        message: getFriendlyApiErrorMessage('INTERNAL_ERROR'),
      };

      return throwError(() => fallbackError);
    })
  );
};
