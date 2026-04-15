import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';

import { ApiError } from '../../../../shared/models/api-error.model';
import { NotaFiscalDetalhe } from '../../../../shared/models/nota-fiscal.model';
import { Produto } from '../../../../shared/models/produto.model';
import { NotasFiscaisService } from '../../services/notas-fiscais';
import { ProdutosService } from '../../../produtos/services/produtos';

@Component({
  selector: 'app-nota-fiscal-detalhe-page',
  imports: [ReactiveFormsModule, RouterLink, DatePipe],
  templateUrl: './nota-fiscal-detalhe-page.html',
  styleUrl: './nota-fiscal-detalhe-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class NotaFiscalDetalhePage {
  private readonly route = inject(ActivatedRoute);
  private readonly formBuilder = inject(FormBuilder);
  private readonly notasFiscaisService = inject(NotasFiscaisService);
  private readonly produtosService = inject(ProdutosService);
  private readonly destroyRef = inject(DestroyRef);

  private readonly notaFiscalId = this.route.snapshot.paramMap.get('id');

  protected readonly detalhe = signal<NotaFiscalDetalhe | null>(null);
  protected readonly produtos = signal<Produto[]>([]);
  protected readonly carregandoDetalhe = signal(true);
  protected readonly carregandoProdutos = signal(true);
  protected readonly adicionandoItem = signal(false);
  protected readonly imprimindoNota = signal(false);
  protected readonly erroMensagem = signal<string | null>(null);
  protected readonly sucessoMensagem = signal<string | null>(null);
  protected readonly erroProdutosMensagem = signal<string | null>(null);

  protected readonly itemForm = this.formBuilder.nonNullable.group({
    produtoId: ['', [Validators.required]],
    quantidade: ['1', [Validators.required, Validators.pattern(/^\d+$/), Validators.min(1)]],
  });

  protected readonly statusNota = computed(() => this.detalhe()?.notaFiscal.status ?? null);
  protected readonly podeAdicionarItens = computed(() => this.statusNota() === 'ABERTA' && !this.adicionandoItem());
  protected readonly podeImprimir = computed(() => this.statusNota() === 'ABERTA' && !this.imprimindoNota());

  constructor() {
    if (!this.notaFiscalId) {
      this.carregandoDetalhe.set(false);
      this.erroMensagem.set('Identificador da nota fiscal nao informado.');
      return;
    }

    this.carregarProdutos();
    this.carregarDetalhe();
  }

  protected adicionarItem(): void {
    this.sucessoMensagem.set(null);
    this.erroMensagem.set(null);

    if (!this.notaFiscalId || !this.podeAdicionarItens()) {
      return;
    }

    if (this.itemForm.invalid) {
      this.itemForm.markAllAsTouched();
      return;
    }

    const raw = this.itemForm.getRawValue();
    const quantidade = Number.parseInt(raw.quantidade, 10);
    if (!Number.isInteger(quantidade) || quantidade <= 0) {
      this.erroMensagem.set('Quantidade deve ser um numero inteiro maior que zero.');
      return;
    }

    const produto = this.produtos().find((candidate) => candidate.id === raw.produtoId);
    if (!produto) {
      this.erroMensagem.set('Selecione um produto valido para adicionar.');
      return;
    }

    this.adicionandoItem.set(true);

    this.notasFiscaisService
      .adicionarItens(this.notaFiscalId, {
        itens: [
          {
            produtoId: produto.id,
            codigoProduto: produto.codigo,
            descricaoProduto: produto.descricao,
            quantidade,
          },
        ],
      })
      .pipe(
        finalize(() => this.adicionandoItem.set(false)),
        takeUntilDestroyed(this.destroyRef)
      )
      .subscribe({
        next: (detalhe) => {
          this.detalhe.set(detalhe);
          this.sucessoMensagem.set('Item adicionado com sucesso.');
          this.itemForm.controls.quantidade.setValue('1');
        },
        error: (error: unknown) => {
          this.erroMensagem.set(this.parseErrorMessage(error));
        },
      });
  }

  protected imprimirNotaFiscal(): void {
    this.sucessoMensagem.set(null);
    this.erroMensagem.set(null);

    if (!this.notaFiscalId || !this.podeImprimir()) {
      return;
    }

    this.imprimindoNota.set(true);

    this.notasFiscaisService
      .imprimirNotaFiscal(this.notaFiscalId)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (detalhe) => {
          this.detalhe.set(detalhe);
          this.notasFiscaisService.requestRefresh();
          this.sucessoMensagem.set('Nota fiscal impressa com sucesso. Status atualizado para FECHADA.');
          this.imprimindoNota.set(false);
        },
        error: (error: unknown) => {
          this.resincronizarDetalheAposErro(this.parseErrorMessage(error));
        },
      });
  }

  protected hasQuantidadeError(): boolean {
    const control = this.itemForm.controls.quantidade;
    return control.invalid && control.touched;
  }

  private carregarDetalhe(): void {
    if (!this.notaFiscalId) {
      return;
    }

    this.carregandoDetalhe.set(true);

    this.notasFiscaisService
      .obterNotaFiscalDetalhe(this.notaFiscalId)
      .pipe(
        finalize(() => this.carregandoDetalhe.set(false)),
        takeUntilDestroyed(this.destroyRef)
      )
      .subscribe({
        next: (detalhe) => {
          this.detalhe.set(detalhe);
        },
        error: (error: unknown) => {
          this.erroMensagem.set(this.parseErrorMessage(error));
        },
      });
  }

  private resincronizarDetalheAposErro(errorMessage: string): void {
    if (!this.notaFiscalId) {
      this.erroMensagem.set(errorMessage);
      return;
    }

    this.notasFiscaisService
      .obterNotaFiscalDetalhe(this.notaFiscalId)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (detalhe) => {
          this.detalhe.set(detalhe);
          this.notasFiscaisService.requestRefresh();
          this.erroMensagem.set(errorMessage);
          this.imprimindoNota.set(false);
        },
        error: () => {
          this.erroMensagem.set(errorMessage);
          this.imprimindoNota.set(false);
        },
      });
  }

  private carregarProdutos(): void {
    this.erroProdutosMensagem.set(null);
    this.carregandoProdutos.set(true);

    this.produtosService
      .listarProdutos()
      .pipe(
        finalize(() => this.carregandoProdutos.set(false)),
        takeUntilDestroyed(this.destroyRef)
      )
      .subscribe({
        next: (produtos) => {
          this.erroProdutosMensagem.set(null);
          this.produtos.set(produtos);

          if (produtos.length > 0 && !this.itemForm.controls.produtoId.value) {
            this.itemForm.controls.produtoId.setValue(produtos[0].id);
          }
        },
        error: () => {
          this.erroProdutosMensagem.set('Nao foi possivel carregar os produtos. Tente novamente.');
          this.produtos.set([]);
        },
      });
  }

  private parseErrorMessage(error: unknown): string {
    const fallbackMessage = 'Nao foi possivel concluir a operacao no momento.';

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
