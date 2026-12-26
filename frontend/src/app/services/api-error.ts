import { HttpErrorResponse } from '@angular/common/http';

import { ApiErrorBody } from '../models/usage.model';

/** Traduz uma falha HTTP em uma mensagem para a tela. */
export function toErrorMessage(error: unknown): string {
  if (error instanceof HttpErrorResponse && [400, 403, 404, 409].includes(error.status)) {
    const body = error.error as ApiErrorBody | null;
    const messages = body?.errors?.map((e) => (e.field ? `${e.field} ${e.message}` : e.message));
    if (messages?.length) {
      return messages.join('; ');
    }
  }
  return 'Não foi possível consultar a API. Verifique se ela está no ar e tente novamente.';
}

/** Indica que a API respondeu 404: a pessoa não tem nenhum evento. */
export function isNotFound(error: unknown): boolean {
  return error instanceof HttpErrorResponse && error.status === 404;
}
