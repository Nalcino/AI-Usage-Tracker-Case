import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';

import { Budget } from '../../models/budget.model';
import { TOOLS, TOOL_ORDER, UsageSummary } from '../../models/usage.model';
import { budgetStatus, usedPercent } from '../../services/budget';

/** Quanto da cota foi usado: valores, situação, barra e gasto por ferramenta. */
@Component({
  selector: 'app-budget-bar',
  imports: [CurrencyPipe, DecimalPipe],
  templateUrl: './budget-bar.html',
  styleUrl: './budget-bar.css',
})
export class BudgetBar {
  readonly budget = input.required<Budget>();
  readonly byTool = input<UsageSummary['by_tool']>({});
  /** Falso quando os valores já aparecem em outro lugar, como no extrato. */
  readonly showValues = input(true);

  protected readonly percent = computed(() => usedPercent(this.budget()));
  protected readonly status = computed(() => budgetStatus(this.budget()));
  protected readonly fillWidth = computed(() => Math.min(this.percent(), 100));

  /** Ferramentas com gasto, sempre na mesma ordem. */
  protected readonly tools = computed(() =>
    TOOL_ORDER.flatMap((tool) => {
      const cost = this.byTool()[tool]?.cost_usd ?? 0;
      return cost > 0 ? [{ label: TOOLS[tool].label, cost }] : [];
    }),
  );
}
