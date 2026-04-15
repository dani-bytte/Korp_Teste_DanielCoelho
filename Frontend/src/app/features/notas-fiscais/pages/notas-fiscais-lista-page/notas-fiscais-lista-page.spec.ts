import '../../../../../test-setup';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { Subject, of } from 'rxjs';
import { describe, expect, it, vi } from 'vitest';

import { NotasFiscaisListaPage } from './notas-fiscais-lista-page';
import { NotasFiscaisService } from '../../services/notas-fiscais';
import { NotaFiscal } from '../../../../shared/models/nota-fiscal.model';

describe('NotasFiscaisListaPage', () => {
  const notasMock: NotaFiscal[] = [
    {
      id: 'nota-1',
      numero: 25,
      status: 'ABERTA',
      criado_em: '2026-04-15T17:08:00Z',
      atualizado_em: '2026-04-15T17:08:00Z',
    },
  ];

  it('carrega notas ao abrir a rota e novamente ao recriar a tela', async () => {
    const refresh$ = new Subject<void>();
    const notasFiscaisServiceMock: Pick<NotasFiscaisService, 'listarNotasFiscais' | 'refreshRequested$'> = {
      listarNotasFiscais: vi.fn().mockReturnValue(of(notasMock)),
      refreshRequested$: refresh$.asObservable(),
    };

    await TestBed.configureTestingModule({
      imports: [NotasFiscaisListaPage],
      providers: [
        provideRouter([]),
        {
          provide: NotasFiscaisService,
          useValue: notasFiscaisServiceMock,
        },
      ],
    }).compileComponents();

    const firstFixture = TestBed.createComponent(NotasFiscaisListaPage);
    firstFixture.detectChanges();

    expect(notasFiscaisServiceMock.listarNotasFiscais).toHaveBeenCalledTimes(1);

    firstFixture.destroy();

    const secondFixture = TestBed.createComponent(NotasFiscaisListaPage);
    secondFixture.detectChanges();

    expect(notasFiscaisServiceMock.listarNotasFiscais).toHaveBeenCalledTimes(2);
  });

  it('recarrega notas quando a janela recupera foco', async () => {
    const refresh$ = new Subject<void>();
    const notasFiscaisServiceMock: Pick<NotasFiscaisService, 'listarNotasFiscais' | 'refreshRequested$'> = {
      listarNotasFiscais: vi.fn().mockReturnValue(of(notasMock)),
      refreshRequested$: refresh$.asObservable(),
    };

    await TestBed.configureTestingModule({
      imports: [NotasFiscaisListaPage],
      providers: [
        provideRouter([]),
        {
          provide: NotasFiscaisService,
          useValue: notasFiscaisServiceMock,
        },
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(NotasFiscaisListaPage);
    fixture.detectChanges();

    expect(notasFiscaisServiceMock.listarNotasFiscais).toHaveBeenCalledTimes(1);

    window.dispatchEvent(new Event('focus'));

    expect(notasFiscaisServiceMock.listarNotasFiscais).toHaveBeenCalledTimes(2);
  });
});
