import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../../environments/environment';
import { CreateProdutoInput, Produto } from '../../../shared/models/produto.model';

@Injectable({
  providedIn: 'root',
})
export class ProdutosService {
  private readonly http = inject(HttpClient);
  private readonly produtosUrl = `${environment.api.estoqueBaseUrl}/produtos`;

  listarProdutos(): Observable<Produto[]> {
    return this.http.get<Produto[]>(this.produtosUrl);
  }

  criarProduto(input: CreateProdutoInput): Observable<Produto> {
    return this.http.post<Produto>(this.produtosUrl, input);
  }
}
