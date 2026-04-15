import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';

import { ApiError } from '../../../../shared/models/api-error.model';
import { Produto } from '../../../../shared/models/produto.model';
import { ProdutosService } from '../../services/produtos';

@Component({
  selector: 'app-produtos-lista-page',
  imports: [RouterLink],
  templateUrl: './produtos-lista-page.html',
  styleUrl: './produtos-lista-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProdutosListaPage {
  private readonly produtosService = inject(ProdutosService);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly produtos = signal<Produto[]>([]);
  protected readonly loading = signal(true);
  protected readonly erroMensagem = signal<string | null>(null);
  private readonly createdCodigo = signal<string | null>(null);

  protected readonly sucessoMensagem = computed(() => {
    const codigo = this.createdCodigo();
    return codigo ? `Produto ${codigo} cadastrado com sucesso.` : null;
  });

  constructor() {
    const state = this.router.getCurrentNavigation()?.extras.state;

    if (!state) {
      this.carregarProdutos();
      return;
    }

    const createdCodigo = state['createdCodigo'];

    if (typeof createdCodigo === 'string' && createdCodigo.length > 0) {
      this.createdCodigo.set(createdCodigo);
    }

    this.carregarProdutos();
  }

  protected recarregarProdutos(): void {
    this.carregarProdutos();
  }

  private carregarProdutos(): void {
    this.loading.set(true);
    this.erroMensagem.set(null);

    this.produtosService
      .listarProdutos()
      .pipe(
        finalize(() => this.loading.set(false)),
        takeUntilDestroyed(this.destroyRef)
      )
      .subscribe({
        next: (produtos) => {
          this.produtos.set(produtos);
        },
        error: (error: unknown) => {
          this.produtos.set([]);
          this.erroMensagem.set(this.parseErrorMessage(error));
        },
      });
  }

  private parseErrorMessage(error: unknown): string {
    const fallbackMessage = 'Nao foi possivel carregar os produtos agora. Tente novamente.';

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
