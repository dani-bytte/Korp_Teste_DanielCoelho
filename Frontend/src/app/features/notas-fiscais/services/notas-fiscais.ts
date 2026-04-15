import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable, Subject } from 'rxjs';

import { environment } from '../../../../environments/environment';
import {
  AddItensNotaFiscalInput,
  CreateNotaFiscalInput,
  NotaFiscal,
  NotaFiscalDetalhe,
} from '../../../shared/models/nota-fiscal.model';

@Injectable({
  providedIn: 'root',
})
export class NotasFiscaisService {
  private readonly http = inject(HttpClient);
  private readonly notasFiscaisUrl = `${environment.api.faturamentoBaseUrl}/notas-fiscais`;
  private readonly refreshRequestedSubject = new Subject<void>();

  readonly refreshRequested$ = this.refreshRequestedSubject.asObservable();

  listarNotasFiscais(): Observable<NotaFiscal[]> {
    return this.http.get<NotaFiscal[]>(this.notasFiscaisUrl);
  }

  criarNotaFiscal(input: CreateNotaFiscalInput): Observable<NotaFiscalDetalhe> {
    return this.http.post<NotaFiscalDetalhe>(this.notasFiscaisUrl, input);
  }

  obterNotaFiscalDetalhe(notaFiscalId: string): Observable<NotaFiscalDetalhe> {
    return this.http.get<NotaFiscalDetalhe>(`${this.notasFiscaisUrl}/${notaFiscalId}`);
  }

  adicionarItens(notaFiscalId: string, input: AddItensNotaFiscalInput): Observable<NotaFiscalDetalhe> {
    return this.http.post<NotaFiscalDetalhe>(`${this.notasFiscaisUrl}/${notaFiscalId}/itens`, input);
  }

  imprimirNotaFiscal(notaFiscalId: string): Observable<NotaFiscalDetalhe> {
    return this.http.post<NotaFiscalDetalhe>(`${this.notasFiscaisUrl}/${notaFiscalId}/imprimir`, {});
  }

  requestRefresh(): void {
    this.refreshRequestedSubject.next();
  }
}
