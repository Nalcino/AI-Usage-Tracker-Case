import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, input } from '@angular/core';

import { UsageSummary } from '../../models/usage.model';

/** Cards com custo total, total de eventos e última atividade do mês. */
@Component({
  selector: 'app-summary-cards',
  imports: [CurrencyPipe, DatePipe, DecimalPipe],
  templateUrl: './summary-cards.html',
  styleUrl: './summary-cards.css',
})
export class SummaryCards {
  readonly summary = input.required<UsageSummary>();
}
