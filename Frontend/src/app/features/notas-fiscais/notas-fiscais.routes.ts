import { Routes } from '@angular/router';

export const NOTAS_FISCAIS_ROUTES: Routes = [
  {
    path: '',
    loadComponent: () =>
      import('./pages/notas-fiscais-lista-page/notas-fiscais-lista-page').then((m) => m.NotasFiscaisListaPage),
  },
  {
    path: 'nova',
    loadComponent: () => import('./pages/nota-fiscal-nova-page/nota-fiscal-nova-page').then((m) => m.NotaFiscalNovaPage),
  },
  {
    path: ':id',
    loadComponent: () =>
      import('./pages/nota-fiscal-detalhe-page/nota-fiscal-detalhe-page').then((m) => m.NotaFiscalDetalhePage),
  },
];
