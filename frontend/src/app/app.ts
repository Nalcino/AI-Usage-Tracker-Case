import { Component, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Observable, Subject, catchError, forkJoin, map, of, startWith, switchMap } from 'rxjs';

import { EventList } from './components/event-list/event-list';
import { SearchForm } from './components/search-form/search-form';
import { SummaryCards } from './components/summary-cards/summary-cards';
import { ToolTable } from './components/tool-table/tool-table';
import { EventPage, UsageQuery, UsageSummary } from './models/usage.model';
import { isNotFound, toErrorMessage } from './services/api-error';
import { monthLabel } from './services/month';
import { UsageService } from './services/usage.service';

/** A tela está sempre em exatamente um destes estados. */
type ViewState =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'empty'; developerId: string }
  | { status: 'error'; message: string }
  | { status: 'success'; summary: UsageSummary; page: EventPage };

/** Situação do botão "Carregar mais", independente do resto da tela. */
interface LoadMoreState {
  loading: boolean;
  error: string;
}

const LOAD_MORE_IDLE: LoadMoreState = { loading: false, error: '' };

/** Tela única: faz as consultas, guarda o estado e o distribui aos componentes. */
@Component({
  selector: 'app-root',
  imports: [SearchForm, SummaryCards, ToolTable, EventList],
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App {
  private readonly usage = inject(UsageService);
  private readonly queries = new Subject<UsageQuery>();
  private lastQuery?: UsageQuery;

  protected readonly state = signal<ViewState>({ status: 'idle' });
  protected readonly more = signal<LoadMoreState>(LOAD_MORE_IDLE);
  protected readonly monthLabel = monthLabel;

  constructor() {
    // switchMap cancela a consulta anterior: uma resposta atrasada nunca
    // substitui o resultado da consulta mais nova.
    this.queries
      .pipe(
        switchMap((query) => this.load(query)),
        takeUntilDestroyed(),
      )
      .subscribe((state) => this.state.set(state));
  }

  /** Inicia uma nova consulta. */
  protected search(query: UsageQuery): void {
    this.lastQuery = query;
    this.more.set(LOAD_MORE_IDLE);
    this.queries.next(query);
  }

  /** Repete a última consulta depois de um erro. */
  protected retry(): void {
    if (this.lastQuery) {
      this.search(this.lastQuery);
    }
  }

  /** Busca a próxima página de eventos e a acrescenta à lista. */
  protected loadMore(): void {
    const before = this.state();
    if (before.status !== 'success' || !before.page.next_token || this.more().loading) {
      return;
    }

    this.more.set({ loading: true, error: '' });
    this.usage.getEvents(before.summary.developer_id, before.page.next_token).subscribe({
      next: (page) => {
        // Se outra consulta começou nesse meio-tempo, esta página não serve mais.
        if (this.state() !== before) {
          return;
        }
        const items = [...before.page.items, ...page.items];
        this.state.set({ ...before, page: { ...page, items } });
        this.more.set(LOAD_MORE_IDLE);
      },
      error: (error: unknown) => {
        if (this.state() === before) {
          this.more.set({ loading: false, error: toErrorMessage(error) });
        }
      },
    });
  }

  /** Busca resumo e eventos em paralelo e converte o resultado em um estado da tela. */
  private load({ developerId, month }: UsageQuery): Observable<ViewState> {
    return forkJoin({
      summary: this.usage.getSummary(developerId, month),
      page: this.usage.getEvents(developerId),
    }).pipe(
      map((data): ViewState => ({ status: 'success', ...data })),
      catchError((error: unknown) =>
        of<ViewState>(
          isNotFound(error)
            ? { status: 'empty', developerId }
            : { status: 'error', message: toErrorMessage(error) },
        ),
      ),
      startWith<ViewState>({ status: 'loading' }),
    );
  }
}
