import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';

import { Budget, Credit } from '../../models/budget.model';
import { UsageSummary } from '../../models/usage.model';
import { forecast } from '../../services/budget';
import { monthLabel } from '../../services/month';
import { BudgetBar } from '../budget-bar/budget-bar';

/** Extrato da pessoa no mês: gasto, cota, projeção e créditos recebidos. */
@Component({
  selector: 'app-statement',
  imports: [BudgetBar, CurrencyPipe, DatePipe, DecimalPipe],
  templateUrl: './statement.html',
  styleUrl: './statement.css',
})
export class Statement {
  readonly name = input.required<string>();
  readonly summary = input.required<UsageSummary>();
  /** Null quando a pessoa não está cadastrada ou o dashboard falhou. */
  readonly budget = input<Budget | null>(null);
  readonly credits = input<Credit[]>([]);

  protected readonly month = computed(() => monthLabel(this.summary().month));

  /** Quanto ainda há na cota; negativo quando ela foi ultrapassada. */
  protected readonly remaining = computed(() => {
    const budget = this.budget();
    return budget ? budget.total_usd - budget.spent_usd : 0;
  });

  protected readonly forecast = computed(() =>
    forecast(this.summary().month, this.summary().total_cost_usd, new Date()),
  );
}
