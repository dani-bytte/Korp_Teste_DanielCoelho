import '../../../../../test-setup';
import { ActivatedRoute } from '@angular/router';
import { TestBed } from '@angular/core/testing';
import { of, throwError } from 'rxjs';
import { describe, expect, it, vi } from 'vitest';

import { NotaFiscalDetalhePage } from './nota-fiscal-detalhe-page';
import { NotasFiscaisService } from '../../services/notas-fiscais';
import { ProdutosService } from '../../../produtos/services/produtos';
import { NotaFiscalDetalhe } from '../../../../shared/models/nota-fiscal.model';

describe('NotaFiscalDetalhePage', () => {
  it('shows an explicit message when product loading fails', async () => {
    const notasFiscaisServiceMock: Pick<
      NotasFiscaisService,
      'obterNotaFiscalDetalhe' | 'adicionarItens' | 'imprimirNotaFiscal' | 'requestRefresh'
    > = {
      obterNotaFiscalDetalhe: vi.fn(),
      adicionarItens: vi.fn(),
      imprimirNotaFiscal: vi.fn(),
      requestRefresh: vi.fn(),
    };

    const produtosServiceMock: Pick<ProdutosService, 'listarProdutos'> = {
      listarProdutos: vi.fn(),
    };

    const detalhe: NotaFiscalDetalhe = {
      notaFiscal: {
        id: 'nota-1',
        numero: 1,
        status: 'ABERTA',
        criado_em: '2026-01-01T00:00:00Z',
        atualizado_em: '2026-01-01T00:00:00Z',
      },
      itens: [],
    };

    vi.mocked(notasFiscaisServiceMock.obterNotaFiscalDetalhe).mockReturnValue(of(detalhe));
    vi.mocked(produtosServiceMock.listarProdutos).mockReturnValue(
      throwError(() => new Error('products unavailable'))
    );

    await TestBed.configureTestingModule({
      imports: [NotaFiscalDetalhePage],
      providers: [
        {
          provide: ActivatedRoute,
          useValue: {
            snapshot: {
              paramMap: {
                get: () => 'nota-1',
              },
            },
          },
        },
        {
          provide: NotasFiscaisService,
          useValue: notasFiscaisServiceMock,
        },
        {
          provide: ProdutosService,
          useValue: produtosServiceMock,
        },
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(NotaFiscalDetalhePage);
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();

    const compiled = fixture.nativeElement as HTMLElement;
    expect(compiled.textContent).toContain('Nao foi possivel carregar os produtos. Tente novamente.');
  });

  it('usa o status retornado pela API apos imprimir com sucesso', async () => {
    const detalheAberto: NotaFiscalDetalhe = {
      notaFiscal: {
        id: 'nota-1',
        numero: 24,
        status: 'ABERTA',
        criado_em: '2026-01-01T00:00:00Z',
        atualizado_em: '2026-01-01T00:00:00Z',
      },
      itens: [
        {
          id: 'item-1',
          nota_fiscal_id: 'nota-1',
          produto_id: 'prod-1',
          codigo_produto: 'OLE-001',
          descricao_produto: 'Oleo de Soja 900ml',
          quantidade: 1,
          criado_em: '2026-01-01T00:00:00Z',
        },
      ],
    };

    const detalheFechado: NotaFiscalDetalhe = {
      notaFiscal: {
        ...detalheAberto.notaFiscal,
        status: 'FECHADA',
        impressa_em: '2026-01-01T00:05:00Z',
        atualizado_em: '2026-01-01T00:05:00Z',
      },
      itens: detalheAberto.itens,
    };

    const notasFiscaisServiceMock: Pick<
      NotasFiscaisService,
      'obterNotaFiscalDetalhe' | 'adicionarItens' | 'imprimirNotaFiscal' | 'requestRefresh'
    > = {
      obterNotaFiscalDetalhe: vi.fn().mockReturnValue(of(detalheAberto)),
      adicionarItens: vi.fn(),
      imprimirNotaFiscal: vi.fn().mockReturnValue(of(detalheFechado)),
      requestRefresh: vi.fn(),
    };

    const produtosServiceMock: Pick<ProdutosService, 'listarProdutos'> = {
      listarProdutos: vi.fn().mockReturnValue(of([])),
    };

    await TestBed.configureTestingModule({
      imports: [NotaFiscalDetalhePage],
      providers: [
        {
          provide: ActivatedRoute,
          useValue: {
            snapshot: {
              paramMap: {
                get: () => 'nota-1',
              },
            },
          },
        },
        {
          provide: NotasFiscaisService,
          useValue: notasFiscaisServiceMock,
        },
        {
          provide: ProdutosService,
          useValue: produtosServiceMock,
        },
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(NotaFiscalDetalhePage);
    fixture.detectChanges();
    await fixture.whenStable();

    (fixture.componentInstance as unknown as { imprimirNotaFiscal: () => void }).imprimirNotaFiscal();
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();

    const compiled = fixture.nativeElement as HTMLElement;
    expect(compiled.textContent).toContain('FECHADA');
    expect(compiled.textContent).toContain('Nota fiscal impressa com sucesso. Status atualizado para FECHADA.');
    expect(notasFiscaisServiceMock.requestRefresh).toHaveBeenCalledTimes(1);
  });

  it('resincroniza o detalhe com o backend quando a impressao falha', async () => {
    const detalheAberto: NotaFiscalDetalhe = {
      notaFiscal: {
        id: 'nota-1',
        numero: 25,
        status: 'ABERTA',
        criado_em: '2026-01-01T00:00:00Z',
        atualizado_em: '2026-01-01T00:00:00Z',
      },
      itens: [
        {
          id: 'item-1',
          nota_fiscal_id: 'nota-1',
          produto_id: 'prod-1',
          codigo_produto: 'OLE-001',
          descricao_produto: 'Oleo de Soja 900ml',
          quantidade: 1,
          criado_em: '2026-01-01T00:00:00Z',
        },
      ],
    };

    const notasFiscaisServiceMock: Pick<
      NotasFiscaisService,
      'obterNotaFiscalDetalhe' | 'adicionarItens' | 'imprimirNotaFiscal' | 'requestRefresh'
    > = {
      obterNotaFiscalDetalhe: vi
        .fn()
        .mockReturnValueOnce(of(detalheAberto))
        .mockReturnValueOnce(of(detalheAberto)),
      adicionarItens: vi.fn(),
      imprimirNotaFiscal: vi.fn().mockReturnValue(
        throwError(() => ({
          code: 'SALDO_INSUFICIENTE',
          message: 'Saldo insuficiente para concluir a operacao.',
        }))
      ),
      requestRefresh: vi.fn(),
    };

    const produtosServiceMock: Pick<ProdutosService, 'listarProdutos'> = {
      listarProdutos: vi.fn().mockReturnValue(of([])),
    };

    await TestBed.configureTestingModule({
      imports: [NotaFiscalDetalhePage],
      providers: [
        {
          provide: ActivatedRoute,
          useValue: {
            snapshot: {
              paramMap: {
                get: () => 'nota-1',
              },
            },
          },
        },
        {
          provide: NotasFiscaisService,
          useValue: notasFiscaisServiceMock,
        },
        {
          provide: ProdutosService,
          useValue: produtosServiceMock,
        },
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(NotaFiscalDetalhePage);
    fixture.detectChanges();
    await fixture.whenStable();

    (fixture.componentInstance as unknown as { imprimirNotaFiscal: () => void }).imprimirNotaFiscal();
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();

    const compiled = fixture.nativeElement as HTMLElement;
    expect(notasFiscaisServiceMock.obterNotaFiscalDetalhe).toHaveBeenCalledTimes(2);
    expect(compiled.textContent).toContain('ABERTA');
    expect(compiled.textContent).toContain('Saldo insuficiente para concluir a operacao.');
    expect(compiled.textContent).not.toContain('Nota fiscal impressa com sucesso. Status atualizado para FECHADA.');
    expect(notasFiscaisServiceMock.requestRefresh).toHaveBeenCalledTimes(1);
  });
});
