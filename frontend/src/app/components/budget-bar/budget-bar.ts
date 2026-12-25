import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';

import { Budget } from '../../models/budget.model';
import { TOOLS, TOOL_ORDER, UsageSummary } from '../../models/usage.model';
import { budgetStatus, usedPercent } from '../../services/budget';

/** Barra do orçamento usado, dividida por ferramenta quando informadas. */
@Component({
  selector: 'app-budget-bar',
  imports: [CurrencyPipe, DecimalPipe],
  templateUrl: './budget-bar.html',
  styleUrl: './budget-bar.css',
})
export class BudgetBar {
  readonly budget = input.required<Budget>();
  readonly byTool = input<UsageSummary['by_tool']>({});

  protected readonly percent = computed(() => usedPercent(this.budget()));
  protected readonly status = computed(() => budgetStatus(this.budget()));
  protected readonly fillWidth = computed(() => Math.min(this.percent(), 100));

  /** Partes da barra, sempre na mesma ordem e cor. */
  protected readonly segments = computed(() =>
    TOOL_ORDER.flatMap((tool) => {
      const cost = this.byTool()[tool]?.cost_usd ?? 0;
      return cost > 0 ? [{ ...TOOLS[tool], cost }] : [];
    }),
  );
}
