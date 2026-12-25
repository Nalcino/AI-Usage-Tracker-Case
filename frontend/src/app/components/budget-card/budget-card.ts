import { CurrencyPipe, DatePipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';

import { Budget, Credit } from '../../models/budget.model';
import { UsageSummary } from '../../models/usage.model';
import { forecast } from '../../services/budget';
import { BudgetBar } from '../budget-bar/budget-bar';

/** Orçamento da pessoa no mês, com projeção e créditos recebidos. */
@Component({
  selector: 'app-budget-card',
  imports: [BudgetBar, CurrencyPipe, DatePipe],
  templateUrl: './budget-card.html',
  styleUrl: './budget-card.css',
})
export class BudgetCard {
  readonly month = input.required<string>();
  readonly budget = input.required<Budget>();
  readonly byTool = input.required<UsageSummary['by_tool']>();
  readonly credits = input.required<Credit[]>();

  protected readonly forecast = computed(() =>
    forecast(this.month(), this.budget().spent_usd, new Date()),
  );
}
