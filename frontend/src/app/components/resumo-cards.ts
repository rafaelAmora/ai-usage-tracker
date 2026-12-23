import { CurrencyPipe, DatePipe } from '@angular/common';
import { Component, input } from '@angular/core';

import { Resumo } from '../models/consumo';

@Component({
  selector: 'app-resumo-cards',
  imports: [CurrencyPipe, DatePipe],
  template: `
    <dl>
      <div class="destaque">
        <dt>Custo total</dt>
        <dd>{{ resumo().total_cost_usd | currency: 'USD' }}</dd>
      </div>
      <div>
        <dt>Total de eventos</dt>
        <dd>{{ resumo().total_events }}</dd>
      </div>
      <div>
        <dt>Última atividade no mês</dt>
        <dd>{{ resumo().last_activity | date: 'dd/MM/yyyy HH:mm' : 'UTC' }} UTC</dd>
      </div>
    </dl>
  `,
  styles: `
    dl {
      display: flex;
      flex-wrap: wrap;
      gap: 0.75rem;
      margin: 1.25rem 0 0;
    }

    div {
      display: flex;
      flex: 1 1 12rem;
      flex-direction: column;
      justify-content: space-between;
      padding: 1rem 1.25rem;
      background: #fff;
    }

    .destaque {
      flex: 2 1 18rem;
      background: var(--ambar);
    }

    dt {
      font-size: 0.875rem;
    }

    dd {
      margin: 0.5rem 0 0;
      font-family: var(--fonte-titulo);
      font-size: 1.25rem;
      font-weight: 600;
      line-height: 1.2;
    }

    .destaque dd {
      font-size: clamp(2.25rem, 9vw, 3.25rem);
      line-height: 1;
    }
  `,
})
export class ResumoCards {
  readonly resumo = input.required<Resumo>();
}
