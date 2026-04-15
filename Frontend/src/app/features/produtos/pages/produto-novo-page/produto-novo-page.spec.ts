import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';
import { Subject } from 'rxjs';

import { ProdutoNovoPage } from './produto-novo-page';
import { ProdutosService } from '../../services/produtos';
import { Produto } from '../../../../shared/models/produto.model';

describe('ProdutoNovoPage', () => {
  it('cancels pending request on destroy and avoids navigation', async () => {
    const response$ = new Subject<Produto>();

    const produtosServiceMock: Pick<ProdutosService, 'criarProduto'> = {
      criarProduto: vi.fn().mockReturnValue(response$.asObservable()),
    };

    const routerMock: Pick<Router, 'navigate'> = {
      navigate: vi.fn().mockResolvedValue(true),
    };

    TestBed.overrideComponent(ProdutoNovoPage, {
      set: {
        template: '',
      },
    });

    await TestBed.configureTestingModule({
      imports: [ProdutoNovoPage],
      providers: [
        {
          provide: ProdutosService,
          useValue: produtosServiceMock,
        },
        {
          provide: Router,
          useValue: routerMock,
        },
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(ProdutoNovoPage);
    const component = fixture.componentInstance as unknown as {
      form: {
        controls: {
          codigo: { setValue: (value: string) => void };
          descricao: { setValue: (value: string) => void };
          saldo: { setValue: (value: string) => void };
        };
      };
      onSubmit: () => void;
    };

    component.form.controls.codigo.setValue('P-001');
    component.form.controls.descricao.setValue('Produto teste');
    component.form.controls.saldo.setValue('3');

    component.onSubmit();

    expect(produtosServiceMock.criarProduto).toHaveBeenCalledTimes(1);

    fixture.destroy();

    expect((response$ as unknown as { observers: unknown[] }).observers.length).toBe(0);

    response$.next({
      id: 'prod-1',
      codigo: 'P-001',
      descricao: 'Produto teste',
      saldo: 3,
      criado_em: '2026-01-01T00:00:00Z',
      atualizado_em: '2026-01-01T00:00:00Z',
    });
    response$.complete();

    expect(routerMock.navigate).not.toHaveBeenCalled();
  });
});
