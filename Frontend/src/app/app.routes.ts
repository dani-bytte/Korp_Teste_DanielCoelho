import { Routes } from '@angular/router';

export const routes: Routes = [
  {
    path: '',
    pathMatch: 'full',
    redirectTo: 'produtos',
  },
  {
    path: 'produtos',
    loadChildren: () => import('./features/produtos/produtos.routes').then((m) => m.PRODUTOS_ROUTES),
  },
  {
    path: 'notas-fiscais',
    loadChildren: () =>
      import('./features/notas-fiscais/notas-fiscais.routes').then((m) => m.NOTAS_FISCAIS_ROUTES),
  },
  {
    path: '**',
    redirectTo: 'produtos',
  },
];
