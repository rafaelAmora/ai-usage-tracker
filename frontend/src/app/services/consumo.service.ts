import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { catchError, forkJoin, map, Observable, of, throwError } from 'rxjs';

import { Consulta, EventoConsumo, Resumo } from '../models/consumo';

const API_URL = '/api';
const LIMITE_EVENTOS = 20;

/** Para a tela, 404 significa "sem dados", não falha. */
function se404<T>(valor: T) {
  return (erro: HttpErrorResponse): Observable<T> =>
    erro.status === 404 ? of(valor) : throwError(() => erro);
}

@Injectable({ providedIn: 'root' })
export class ConsumoService {
  private readonly http = inject(HttpClient);

  /** Busca o resumo do mês (AAAA-MM) e os eventos recentes, em paralelo. */
  consultar(developerId: string, mes: string): Observable<Consulta> {
    const base = `${API_URL}/developers/${encodeURIComponent(developerId)}`;

    // forkJoin é o Promise.all dos Observables
    return forkJoin({
      resumo: this.http
        .get<Resumo>(`${base}/summary`, { params: { month: mes } })
        .pipe(catchError(se404<Resumo | null>(null))),
      eventos: this.http
        .get<{ items: EventoConsumo[] }>(`${base}/events`, { params: { limit: LIMITE_EVENTOS } })
        .pipe(
          map((resposta) => resposta.items),
          catchError(se404<EventoConsumo[]>([])),
        ),
    });
  }
}
