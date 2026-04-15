import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';

import { ApiError } from '../../../../shared/models/api-error.model';
import { CreateProdutoInput } from '../../../../shared/models/produto.model';
import { ProdutosService } from '../../services/produtos';

type ProdutoField = 'codigo' | 'descricao' | 'saldo';

@Component({
  selector: 'app-produto-novo-page',
  imports: [ReactiveFormsModule, RouterLink],
  templateUrl: './produto-novo-page.html',
  styleUrl: './produto-novo-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProdutoNovoPage {
  private readonly formBuilder = inject(FormBuilder);
  private readonly produtosService = inject(ProdutosService);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly enviando = signal(false);
  protected readonly erroFormulario = signal<string | null>(null);
  protected readonly submitTentado = signal(false);

  protected readonly form = this.formBuilder.nonNullable.group({
    codigo: ['', [Validators.required, Validators.maxLength(50)]],
    descricao: ['', [Validators.required, Validators.maxLength(255)]],
    saldo: ['1', [Validators.required, Validators.pattern(/^\d+$/), Validators.min(1)]],
  });

  protected onSubmit(): void {
    this.submitTentado.set(true);
    this.erroFormulario.set(null);

    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    const value = this.form.getRawValue();
    const saldo = Number.parseInt(value.saldo, 10);

    if (!Number.isInteger(saldo) || saldo <= 0) {
      this.erroFormulario.set('Saldo inicial deve ser um numero inteiro maior que zero.');
      return;
    }

    const input: CreateProdutoInput = {
      codigo: value.codigo.trim(),
      descricao: value.descricao.trim(),
      saldo,
    };

    this.enviando.set(true);

    this.produtosService
      .criarProduto(input)
      .pipe(
        finalize(() => this.enviando.set(false)),
        takeUntilDestroyed(this.destroyRef)
      )
      .subscribe({
        next: (produto) => {
          this.router.navigate(['/produtos'], { state: { createdCodigo: produto.codigo } });
        },
        error: (error: unknown) => {
          this.erroFormulario.set(this.parseErrorMessage(error));
        },
      });
  }

  protected hasError(field: ProdutoField): boolean {
    const control = this.form.controls[field];
    return control.invalid && (control.touched || this.submitTentado());
  }

  protected firstError(field: ProdutoField): string | null {
    const control = this.form.controls[field];

    if (!this.hasError(field)) {
      return null;
    }

    if (control.hasError('required')) {
      return 'Campo obrigatorio.';
    }

    if (control.hasError('maxlength')) {
      const maxLength = control.getError('maxlength') as { requiredLength: number };
      return `Use no maximo ${maxLength.requiredLength} caracteres.`;
    }

    if (control.hasError('pattern')) {
      return 'Informe um numero inteiro maior que zero.';
    }

    if (control.hasError('min')) {
      return 'Informe um numero inteiro maior que zero.';
    }

    return 'Valor invalido.';
  }

  private parseErrorMessage(error: unknown): string {
    const fallbackMessage = 'Nao foi possivel cadastrar o produto agora. Tente novamente.';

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
