import { CurrencyPipe, DecimalPipe, KeyValuePipe, PercentPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';

import { ResumoFerramenta, UNIDADES } from '../models/consumo';

@Component({
  selector: 'app-tabela-ferramentas',
  imports: [CurrencyPipe, DecimalPipe, KeyValuePipe, PercentPipe],
  template: `
    <h2>Consumo por ferramenta</h2>
    <table>
      <thead>
        <tr>
          <th scope="col">Ferramenta</th>
          <th scope="col" class="numero">Quantidade</th>
          <th scope="col" class="numero">Custo</th>
          <th scope="col" class="numero">Eventos</th>
        </tr>
      </thead>
      <tbody>
        @for (ferramenta of porFerramenta() | keyvalue; track ferramenta.key) {
          @let parte = parteDoCusto(ferramenta.value.cost_usd);
          <tr>
            <td class="ferramenta">
              {{ ferramenta.key }}
              <div class="barra"><div [style.width.%]="parte * 100"></div></div>
              <small>{{ parte | percent }} do custo</small>
            </td>
            <td class="numero">
              {{ ferramenta.value.quantity | number: '1.0-4' }} {{ unidades[ferramenta.key] }}
            </td>
            <td class="numero">{{ ferramenta.value.cost_usd | currency: 'USD' }}</td>
            <td class="numero">{{ ferramenta.value.events }}</td>
          </tr>
        }
      </tbody>
    </table>
  `,
  styles: `
    .ferramenta {
      width: 40%;
    }

    .barra {
      height: 0.5rem;
      margin: 0.375rem 0 0.25rem;
      background: var(--linha);
    }

    .barra div {
      height: 100%;
      background: var(--pinho);
    }

    small {
      color: var(--tinta-suave);
    }
  `,
})
export class TabelaFerramentas {
  readonly porFerramenta = input.required<Record<string, ResumoFerramenta>>();
  protected readonly unidades = UNIDADES;

  private readonly custoTotal = computed(() =>
    Object.values(this.porFerramenta()).reduce((total, { cost_usd }) => total + cost_usd, 0),
  );

  protected parteDoCusto(custo: number): number {
    return this.custoTotal() > 0 ? custo / this.custoTotal() : 0;
  }
}
