import { DatePipe, registerLocaleData } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import localePt from '@angular/common/locales/pt';
import { Component, computed, inject, LOCALE_ID, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { catchError, map, of, startWith, Subject, switchMap } from 'rxjs';

import { ListaEventos } from './components/lista-eventos';
import { ResumoCards } from './components/resumo-cards';
import { TabelaFerramentas } from './components/tabela-ferramentas';
import { EventoConsumo, Resumo } from './models/consumo';
import { ConsumoService } from './services/consumo.service';

registerLocaleData(localePt);

type EstadoTela =
  | { tipo: 'inicial' }
  | { tipo: 'carregando' }
  | { tipo: 'vazio' }
  | { tipo: 'erro'; mensagem: string }
  | { tipo: 'sucesso'; resumo: Resumo | null; eventos: EventoConsumo[] };

interface CorpoErro {
  errors?: { field: string; message: string }[];
}

function mensagemDeErro(erro: HttpErrorResponse): string {
  if ([0, 502, 503, 504].includes(erro.status)) {
    return 'Não foi possível acessar a API. Tente novamente.';
  }

  const erros = (erro.error as CorpoErro | null)?.errors;
  if (erro.status === 400 && erros?.length) {
    return erros.map(({ field, message }) => `${field}: ${message}`).join('; ');
  }

  return 'Ocorreu um erro inesperado.';
}

@Component({
  selector: 'app-root',
  imports: [DatePipe, FormsModule, ResumoCards, TabelaFerramentas, ListaEventos],
  providers: [{ provide: LOCALE_ID, useValue: 'pt-BR' }],
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App {
  private readonly servico = inject(ConsumoService);
  private readonly buscas = new Subject<{ developerId: string; mes: string }>();

  protected readonly developerId = signal('');
  protected readonly mes = signal(new Date().toISOString().slice(0, 7));
  protected readonly podeBuscar = computed(
    () => this.developerId().trim() !== '' && this.mes() !== '',
  );
  readonly estado = signal<EstadoTela>({ tipo: 'inicial' });

  constructor() {
    this.buscas
      .pipe(
        // switchMap: se vier uma busca nova, cancela a anterior
        switchMap(({ developerId, mes }) =>
          this.servico.consultar(developerId, mes).pipe(
            map((dados): EstadoTela =>
              dados.resumo || dados.eventos.length > 0
                ? { tipo: 'sucesso', ...dados }
                : { tipo: 'vazio' },
            ),
            startWith<EstadoTela>({ tipo: 'carregando' }),
            catchError((erro: HttpErrorResponse) =>
              of<EstadoTela>({ tipo: 'erro', mensagem: mensagemDeErro(erro) }),
            ),
          ),
        ),
        takeUntilDestroyed(),
      )
      .subscribe((estado) => this.estado.set(estado));
  }

  protected buscar(): void {
    if (this.podeBuscar()) {
      this.buscas.next({ developerId: this.developerId().trim(), mes: this.mes() });
    }
  }
}
