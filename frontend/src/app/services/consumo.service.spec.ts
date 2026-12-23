import { HttpErrorResponse, provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { Consulta, EventoConsumo, Resumo } from '../models/consumo';
import { ConsumoService } from './consumo.service';

const URL_RESUMO = '/api/developers/dev-123/summary?month=2026-11';
const URL_EVENTOS = '/api/developers/dev-123/events?limit=20';

const evento: EventoConsumo = {
  event_id: '00000000-0000-4000-8000-000000000004',
  tool: 'devin',
  quantity: 4,
  cost_usd: 9,
  timestamp: '2026-11-27T16:45:00Z',
};

const resumo: Resumo = {
  developer_id: 'dev-123',
  month: '2026-11',
  total_cost_usd: 9,
  total_events: 1,
  by_tool: { devin: { quantity: 4, cost_usd: 9, events: 1 } },
  last_activity: '2026-11-27T16:45:00Z',
};

describe('ConsumoService', () => {
  let service: ConsumoService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(ConsumoService);
    http = TestBed.inject(HttpTestingController);
  });

  // Falha se alguma chamada inesperada tiver sido feita.
  afterEach(() => http.verify());

  it('busca o resumo do mês e os eventos recentes', () => {
    let recebido: Consulta | undefined;
    service.consultar('dev-123', '2026-11').subscribe((dados) => (recebido = dados));

    // As duas estão abertas antes de qualquer resposta: são paralelas.
    const chamadaResumo = http.expectOne(URL_RESUMO);
    const chamadaEventos = http.expectOne(URL_EVENTOS);
    chamadaResumo.flush(resumo);
    chamadaEventos.flush({ items: [evento] });

    expect(recebido).toEqual({ resumo, eventos: [evento] });
  });

  it('codifica o developer_id na URL', () => {
    service.consultar('ana silva', '2026-11').subscribe();

    http.expectOne('/api/developers/ana%20silva/summary?month=2026-11').flush(resumo);
    http.expectOne('/api/developers/ana%20silva/events?limit=20').flush({ items: [] });
  });

  it('trata 404 como ausência de dados', () => {
    let recebido: Consulta | undefined;
    service.consultar('dev-123', '2026-11').subscribe((dados) => (recebido = dados));

    const naoEncontrado = { status: 404, statusText: 'Not Found' };
    http.expectOne(URL_RESUMO).flush({ error: 'nenhum evento encontrado' }, naoEncontrado);
    http.expectOne(URL_EVENTOS).flush({ error: 'nenhum evento encontrado' }, naoEncontrado);

    expect(recebido).toEqual({ resumo: null, eventos: [] });
  });

  it('repassa os outros erros para quem chamou', () => {
    let recebido: Consulta | undefined;
    let erro: HttpErrorResponse | undefined;
    service.consultar('dev-123', '2026-11').subscribe({
      next: (dados) => (recebido = dados),
      error: (e: HttpErrorResponse) => (erro = e),
    });

    const chamadaResumo = http.expectOne(URL_RESUMO);
    const chamadaEventos = http.expectOne(URL_EVENTOS);
    chamadaResumo.flush({ error: 'erro interno' }, { status: 500, statusText: 'Server Error' });

    expect(erro?.status).toBe(500);
    expect(recebido).toBeUndefined();
    // Como no Promise.all, um erro encerra tudo. O forkJoin ainda cancela a outra chamada.
    expect(chamadaEventos.cancelled).toBe(true);
  });
});
