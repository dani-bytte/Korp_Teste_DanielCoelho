import { DOCUMENT } from '@angular/common';
import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { EMPTY, fromEvent, merge, of } from 'rxjs';
import { filter, finalize } from 'rxjs/operators';

import { ApiError } from '../../../../shared/models/api-error.model';
import { NotaFiscal } from '../../../../shared/models/nota-fiscal.model';
import { NotasFiscaisService } from '../../services/notas-fiscais';

@Component({
  selector: 'app-notas-fiscais-lista-page',
  imports: [RouterLink, DatePipe],
  templateUrl: './notas-fiscais-lista-page.html',
  styleUrl: './notas-fiscais-lista-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class NotasFiscaisListaPage {
  private readonly document = inject(DOCUMENT);
  private readonly notasFiscaisService = inject(NotasFiscaisService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly notasFiscais = signal<NotaFiscal[]>([]);
  protected readonly loading = signal(true);
  protected readonly erroMensagem = signal<string | null>(null);

  constructor() {
    const windowRef = this.document.defaultView;
    const focus$ = windowRef ? fromEvent(windowRef, 'focus') : EMPTY;
    const visibilityChange$ = fromEvent(this.document, 'visibilitychange').pipe(
      filter(() => this.document.visibilityState === 'visible')
    );

    merge(of(null), focus$, visibilityChange$, this.notasFiscaisService.refreshRequested$)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe(() => {
        this.carregarNotas();
      });
  }

  protected recarregarNotas(): void {
    this.carregarNotas();
  }

  private carregarNotas(): void {
    this.loading.set(true);
    this.erroMensagem.set(null);

    this.notasFiscaisService
      .listarNotasFiscais()
      .pipe(
        finalize(() => this.loading.set(false)),
        takeUntilDestroyed(this.destroyRef)
      )
      .subscribe({
        next: (notasFiscais) => {
          this.notasFiscais.set(notasFiscais);
        },
        error: (error: unknown) => {
          this.notasFiscais.set([]);
          this.erroMensagem.set(this.parseErrorMessage(error));
        },
      });
  }

  private parseErrorMessage(error: unknown): string {
    const fallbackMessage = 'Nao foi possivel carregar as notas fiscais no momento.';

    if (this.isApiError(error)) {
      return error.message;
    }

    return fallbackMessage;
  }

  private isApiError(error: unknown): error is ApiError {
    return (
      typeof error === 'object' &&
      error !== null &&
      'code' in error &&
      'message' in error &&
      typeof error.code === 'string' &&
      typeof error.message === 'string'
    );
  }
}
