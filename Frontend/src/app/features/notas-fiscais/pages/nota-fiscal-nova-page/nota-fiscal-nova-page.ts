import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';

import { ApiError } from '../../../../shared/models/api-error.model';
import { NotaFiscalItemInput } from '../../../../shared/models/nota-fiscal.model';
import { Produto } from '../../../../shared/models/produto.model';
import { NotasFiscaisService } from '../../services/notas-fiscais';
import { ProdutosService } from '../../../produtos/services/produtos';

@Component({
  selector: 'app-nota-fiscal-nova-page',
  imports: [ReactiveFormsModule, RouterLink],
  templateUrl: './nota-fiscal-nova-page.html',
  styleUrl: './nota-fiscal-nova-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class NotaFiscalNovaPage {
  private readonly formBuilder = inject(FormBuilder);
  private readonly router = inject(Router);
  private readonly notasFiscaisService = inject(NotasFiscaisService);
  private readonly produtosService = inject(ProdutosService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly carregandoProdutos = signal(true);
  protected readonly falhaCarregamentoProdutos = signal(false);
  protected readonly salvando = signal(false);
  protected readonly erroMensagem = signal<string | null>(null);
  protected readonly produtos = signal<Produto[]>([]);
  protected readonly itensSelecionados = signal<NotaFiscalItemInput[]>([]);

  protected readonly itemForm = this.formBuilder.nonNullable.group({
    produtoId: ['', [Validators.required]],
    quantidade: ['1', [Validators.required, Validators.pattern(/^\d+$/), Validators.min(1)]],
  });

  protected readonly totalItens = computed(() =>
    this.itensSelecionados().reduce((total, item) => total + item.quantidade, 0)
  );

  constructor() {
    this.carregarProdutos();
  }

  protected adicionarItem(): void {
    this.erroMensagem.set(null);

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

    const itensAtuais = [...this.itensSelecionados()];
    const itemExistenteIndex = itensAtuais.findIndex((item) => item.produtoId === produto.id);

    if (itemExistenteIndex >= 0) {
      const itemExistente = itensAtuais[itemExistenteIndex];
      itensAtuais[itemExistenteIndex] = {
        ...itemExistente,
        quantidade: itemExistente.quantidade + quantidade,
      };
    } else {
      itensAtuais.push({
        produtoId: produto.id,
        codigoProduto: produto.codigo,
        descricaoProduto: produto.descricao,
        quantidade,
      });
    }

    this.itensSelecionados.set(itensAtuais);
    this.itemForm.controls.quantidade.setValue('1');
  }

  protected removerItem(produtoId: string): void {
    this.itensSelecionados.update((itens) => itens.filter((item) => item.produtoId !== produtoId));
  }

  protected criarNotaFiscal(): void {
    this.erroMensagem.set(null);

    if (this.itensSelecionados().length === 0) {
      this.erroMensagem.set('Adicione ao menos um item para criar a nota fiscal.');
      return;
    }

    this.salvando.set(true);

    this.notasFiscaisService
      .criarNotaFiscal({ itens: this.itensSelecionados() })
      .pipe(
        finalize(() => this.salvando.set(false)),
        takeUntilDestroyed(this.destroyRef)
      )
      .subscribe({
        next: (detalhe) => {
          this.router.navigate(['/notas-fiscais', detalhe.notaFiscal.id], {
            state: { createdNumero: detalhe.notaFiscal.numero },
          });
        },
        error: (error: unknown) => {
          this.erroMensagem.set(this.parseErrorMessage(error));
        },
      });
  }

  protected hasQuantidadeError(): boolean {
    const control = this.itemForm.controls.quantidade;
    return control.invalid && control.touched;
  }

  protected tentarCarregarProdutos(): void {
    this.carregarProdutos();
  }

  private carregarProdutos(): void {
    this.carregandoProdutos.set(true);
    this.falhaCarregamentoProdutos.set(false);

    this.produtosService
      .listarProdutos()
      .pipe(
        finalize(() => this.carregandoProdutos.set(false)),
        takeUntilDestroyed(this.destroyRef)
      )
      .subscribe({
        next: (produtos) => {
          this.produtos.set(produtos);
          this.falhaCarregamentoProdutos.set(false);

          if (produtos.length > 0 && !this.itemForm.controls.produtoId.value) {
            this.itemForm.controls.produtoId.setValue(produtos[0].id);
          }
        },
        error: (error: unknown) => {
          this.produtos.set([]);
          this.falhaCarregamentoProdutos.set(true);
          this.erroMensagem.set(this.parseErrorMessage(error));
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
