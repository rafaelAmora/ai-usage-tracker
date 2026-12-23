import { HttpErrorResponse } from '@angular/common/http';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { of, throwError } from 'rxjs';

import { App } from './app';
import { Consulta } from './models/consumo';
import { ConsumoService } from './services/consumo.service';

const comDados: Consulta = {
  resumo: {
    developer_id: 'dev-123',
    month: '2026-11',
    total_cost_usd: 57.19,
    total_events: 4,
    by_tool: {
      devin: { quantity: 14.5, cost_usd: 32.63, events: 2 },
      copilot: { quantity: 120, cost_usd: 4.8, events: 1 },
      bedrock: { quantity: 52000, cost_usd: 19.76, events: 1 },
    },
    last_activity: '2026-11-27T16:45:00Z',
  },
  eventos: [
    {
      event_id: '00000000-0000-4000-8000-000000000004',
      tool: 'devin',
      quantity: 4,
      cost_usd: 9,
      timestamp: '2026-11-27T16:45:00Z',
    },
  ],
};

describe('App', () => {
  const consultar = vi.fn<ConsumoService['consultar']>();
  let fixture: ComponentFixture<App>;
  let tela: HTMLElement;

  beforeEach(async () => {
    consultar.mockReset();
    TestBed.configureTestingModule({
      imports: [App],
      providers: [{ provide: ConsumoService, useValue: { consultar } }],
    });
    fixture = TestBed.createComponent(App);
    tela = fixture.nativeElement;
    await fixture.whenStable();
  });

  async function buscar(developerId: string): Promise<void> {
    const campo = tela.querySelector<HTMLInputElement>('#developer-id')!;
    campo.value = developerId;
    campo.dispatchEvent(new Event('input'));
    await fixture.whenStable();

    tela.querySelector<HTMLButtonElement>('button')!.click();
    await fixture.whenStable();
  }

  it('mostra o custo total quando há dados', async () => {
    consultar.mockReturnValue(of(comDados));
    await buscar('dev-123');

    expect(tela.querySelector('app-resumo-cards')?.textContent).toContain('57,19');
  });

  it('mostra a mensagem de vazio quando não há dados', async () => {
    consultar.mockReturnValue(of({ resumo: null, eventos: [] }));
    await buscar('dev-999');

    expect(tela.textContent).toContain('Nenhum consumo encontrado para este developer.');
  });

  it('mostra que a API está indisponível', async () => {
    consultar.mockReturnValue(throwError(() => new HttpErrorResponse({ status: 503 })));
    await buscar('dev-123');

    expect(tela.querySelector('[role="alert"]')?.textContent).toContain(
      'Não foi possível acessar a API. Tente novamente.',
    );
  });

  it('permite buscar de novo depois de um erro', async () => {
    consultar.mockReturnValueOnce(throwError(() => new HttpErrorResponse({ status: 0 })));
    await buscar('dev-123');
    expect(tela.querySelector('[role="alert"]')).not.toBeNull();

    consultar.mockReturnValueOnce(of(comDados));
    await buscar('dev-123');

    expect(tela.querySelector('[role="alert"]')).toBeNull();
    expect(tela.querySelector('app-resumo-cards')?.textContent).toContain('57,19');
  });
});
