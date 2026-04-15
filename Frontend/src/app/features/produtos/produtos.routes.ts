import { Routes } from '@angular/router';

export const PRODUTOS_ROUTES: Routes = [
  {
    path: '',
    loadComponent: () =>
      import('./pages/produtos-lista-page/produtos-lista-page').then((m) => m.ProdutosListaPage),
  },
  {
    path: 'novo',
    loadComponent: () => import('./pages/produto-novo-page/produto-novo-page').then((m) => m.ProdutoNovoPage),
  },
];
