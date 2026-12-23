import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, input } from '@angular/core';

import { EventoConsumo, UNIDADES } from '../models/consumo';

@Component({
  selector: 'app-lista-eventos',
  imports: [CurrencyPipe, DatePipe, DecimalPipe],
  template: `
    <h2>Eventos recentes (todos os meses)</h2>
    <table>
      <thead>
        <tr>
          <th scope="col">Data (UTC)</th>
          <th scope="col">Ferramenta</th>
          <th scope="col" class="numero">Quantidade</th>
          <th scope="col" class="numero">Custo</th>
        </tr>
      </thead>
      <tbody>
        @for (evento of eventos(); track evento.timestamp + evento.event_id) {
          <tr>
            <td>{{ evento.timestamp | date: 'dd/MM/yyyy HH:mm' : 'UTC' }}</td>
            <td>{{ evento.tool }}</td>
            <td class="numero">
              {{ evento.quantity | number: '1.0-4' }} {{ unidades[evento.tool] }}
            </td>
            <td class="numero">{{ evento.cost_usd | currency: 'USD' }}</td>
          </tr>
        }
      </tbody>
    </table>
  `,
})
export class ListaEventos {
  readonly eventos = input.required<EventoConsumo[]>();
  protected readonly unidades = UNIDADES;
}
