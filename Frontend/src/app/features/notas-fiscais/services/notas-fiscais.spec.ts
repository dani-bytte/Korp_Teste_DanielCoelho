import '../../../../test-setup';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';

import { CreateNotaFiscalInput, NotaFiscal } from '../../../shared/models/nota-fiscal.model';
import { NotasFiscaisService } from './notas-fiscais';

describe('NotasFiscaisService', () => {
  let service: NotasFiscaisService;
  let httpMock: HttpTestingController;

  const baseUrl = 'http://localhost:8082/api/notas-fiscais';

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });

    service = TestBed.inject(NotasFiscaisService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('deve listar notas fiscais', () => {
    const notasMock: NotaFiscal[] = [
      {
        id: '1',
        numero: 10,
        status: 'ABERTA',
        criado_em: '2026-01-01T00:00:00Z',
        atualizado_em: '2026-01-01T00:00:00Z',
      },
    ];

    service.listarNotasFiscais().subscribe((response: NotaFiscal[]) => {
      expect(response).toEqual(notasMock);
    });

    const req = httpMock.expectOne(baseUrl);
    expect(req.request.method).toBe('GET');
    req.flush(notasMock);
  });

  it('deve criar nota fiscal', () => {
    const input: CreateNotaFiscalInput = {
      itens: [
        {
          produtoId: 'p1',
          codigoProduto: 'P001',
          descricaoProduto: 'Produto 1',
          quantidade: 2,
        },
      ],
    };

    service.criarNotaFiscal(input).subscribe();

    const req = httpMock.expectOne(baseUrl);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual(input);
    req.flush({
      notaFiscal: {
        id: 'n1',
        numero: 1,
        status: 'ABERTA',
        criado_em: '2026-01-01T00:00:00Z',
        atualizado_em: '2026-01-01T00:00:00Z',
      },
      itens: [],
    });
  });

  it('deve obter detalhe da nota fiscal', () => {
    service.obterNotaFiscalDetalhe('nota-1').subscribe();

    const req = httpMock.expectOne(`${baseUrl}/nota-1`);
    expect(req.request.method).toBe('GET');
    req.flush({
      notaFiscal: {
        id: 'n1',
        numero: 1,
        status: 'ABERTA',
        criado_em: '2026-01-01T00:00:00Z',
        atualizado_em: '2026-01-01T00:00:00Z',
      },
      itens: [],
    });
  });

  it('deve adicionar itens em nota fiscal', () => {
    const input = {
      itens: [
        {
          produtoId: 'p1',
          codigoProduto: 'P001',
          descricaoProduto: 'Produto 1',
          quantidade: 1,
        },
      ],
    };

    service.adicionarItens('nota-1', input).subscribe();

    const req = httpMock.expectOne(`${baseUrl}/nota-1/itens`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual(input);
    req.flush({
      notaFiscal: {
        id: 'n1',
        numero: 1,
        status: 'ABERTA',
        criado_em: '2026-01-01T00:00:00Z',
        atualizado_em: '2026-01-01T00:00:00Z',
      },
      itens: [],
    });
  });

  it('deve imprimir nota fiscal', () => {
    service.imprimirNotaFiscal('nota-1').subscribe();

    const req = httpMock.expectOne(`${baseUrl}/nota-1/imprimir`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({});
    req.flush({
      notaFiscal: {
        id: 'n1',
        numero: 1,
        status: 'FECHADA',
        criado_em: '2026-01-01T00:00:00Z',
        atualizado_em: '2026-01-01T00:00:00Z',
      },
      itens: [],
    });
  });
});
