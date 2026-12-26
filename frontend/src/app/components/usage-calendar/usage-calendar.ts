import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input, linkedSignal } from '@angular/core';

import { DailyUsage } from '../../models/budget.model';
import { TOOLS, TOOL_ORDER } from '../../models/usage.model';
import { daysInMonth } from '../../services/budget';
import { costLevel, firstWeekday } from '../../services/calendar';

/** Calendário do mês: quanto mais forte o verde, maior o gasto do dia. */
@Component({
  selector: 'app-usage-calendar',
  imports: [CurrencyPipe, DecimalPipe],
  templateUrl: './usage-calendar.html',
  styleUrl: './usage-calendar.css',
})
export class UsageCalendar {
  readonly month = input.required<string>();
  readonly daily = input.required<DailyUsage[]>();

  protected readonly weekdays = ['dom', 'seg', 'ter', 'qua', 'qui', 'sex', 'sáb'];

  /** Coluna em que o dia 1 é desenhado; os demais dias seguem em ordem. */
  protected readonly firstColumn = computed(() => firstWeekday(this.month()) + 1);

  /** Uma célula por dia do mês, inclusive os dias sem uso. */
  protected readonly days = computed(() => {
    const max = Math.max(0, ...this.daily().map((day) => day.total_cost_usd));
    const byDay = new Map(this.daily().map((day) => [Number(day.date.slice(8)), day]));

    return Array.from({ length: daysInMonth(this.month()) }, (_, index) => {
      const day = index + 1;
      const usage = byDay.get(day);
      const total = usage?.total_cost_usd ?? 0;
      return {
        day,
        total,
        level: costLevel(total, max),
        parts: TOOL_ORDER.flatMap((tool) => {
          const cost = usage?.by_tool[tool] ?? 0;
          return cost > 0 ? [{ label: TOOLS[tool].label, cost }] : [];
        }),
      };
    });
  });

  /** Dia detalhado abaixo do calendário. Começa no de maior gasto e volta a ele se os dados mudarem. */
  protected readonly selected = linkedSignal(() =>
    this.days().reduce((top, day) => (day.total > top.total ? day : top)),
  );
}
