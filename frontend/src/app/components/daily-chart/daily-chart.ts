import { CurrencyPipe } from '@angular/common';
import { Component, computed, input, signal } from '@angular/core';

import { DailyUsage } from '../../models/budget.model';
import { TOOLS, TOOL_ORDER } from '../../models/usage.model';
import { daysInMonth } from '../../services/budget';
import { axisTicks } from '../../services/chart';

/** Gráfico de colunas com o custo de cada dia, empilhado por ferramenta. */
@Component({
  selector: 'app-daily-chart',
  imports: [CurrencyPipe],
  templateUrl: './daily-chart.html',
  styleUrl: './daily-chart.css',
})
export class DailyChart {
  readonly month = input.required<string>();
  readonly daily = input.required<DailyUsage[]>();

  /** Dia sob o mouse ou com foco, mostrado no balão. */
  protected readonly activeDay = signal<number | null>(null);

  protected readonly ticks = computed(() =>
    axisTicks(Math.max(0, ...this.daily().map((day) => day.total_cost_usd))),
  );

  /** Uma coluna por dia do mês, inclusive os dias sem uso. */
  protected readonly columns = computed(() => {
    const max = this.ticks()[0];
    const byDay = new Map(this.daily().map((day) => [Number(day.date.slice(8)), day]));
    const count = daysInMonth(this.month());

    return Array.from({ length: count }, (_, index) => {
      const day = index + 1;
      const usage = byDay.get(day);
      return {
        day,
        total: usage?.total_cost_usd ?? 0,
        height: ((usage?.total_cost_usd ?? 0) / max) * 100,
        position: (index / (count - 1)) * 100,
        showLabel: index % 3 === 0,
        parts: TOOL_ORDER.flatMap((tool) => {
          const cost = usage?.by_tool[tool] ?? 0;
          return cost > 0 ? [{ ...TOOLS[tool], cost }] : [];
        }),
      };
    });
  });

  protected readonly activeColumn = computed(() =>
    this.columns().find((column) => column.day === this.activeDay()),
  );

  /** Legenda só com as ferramentas usadas no mês. */
  protected readonly legend = computed(() =>
    TOOL_ORDER.filter((tool) => this.daily().some((day) => day.by_tool[tool])).map(
      (tool) => TOOLS[tool],
    ),
  );

  /** Custo de uma ferramenta em um dia, para a versão em tabela. */
  protected costOf(parts: { label: string; cost: number }[], label: string): number {
    return parts.find((part) => part.label === label)?.cost ?? 0;
  }
}
