import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, input, output } from '@angular/core';

import { TOOLS, UsageEvent } from '../../models/usage.model';

/** Lista dos eventos mais recentes, com botão para carregar mais. */
@Component({
  selector: 'app-event-list',
  imports: [CurrencyPipe, DatePipe, DecimalPipe],
  templateUrl: './event-list.html',
  styleUrl: './event-list.css',
})
export class EventList {
  readonly events = input.required<UsageEvent[]>();
  readonly hasMore = input(false);
  readonly loadingMore = input(false);
  readonly error = input('');
  readonly loadMore = output<void>();

  protected readonly tools = TOOLS;
}
