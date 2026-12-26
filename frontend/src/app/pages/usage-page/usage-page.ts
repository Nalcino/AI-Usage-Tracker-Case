import { Component, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router } from '@angular/router';
import { Observable, Subject, catchError, forkJoin, map, of, startWith, switchMap } from 'rxjs';

import { BudgetCard } from '../../components/budget-card/budget-card';
import { DailyChart } from '../../components/daily-chart/daily-chart';
import { EventList } from '../../components/event-list/event-list';
import { SearchForm } from '../../components/search-form/search-form';
import { SummaryCards } from '../../components/summary-cards/summary-cards';
import { TipsBox } from '../../components/tips-box/tips-box';
import { ToolTable } from '../../components/tool-table/tool-table';
import { Dashboard } from '../../models/budget.model';
import { EventPage, UsageQuery, UsageSummary } from '../../models/usage.model';
import { isNotFound, toErrorMessage } from '../../services/api-error';
import { monthLabel } from '../../services/month';
import { UsageService } from '../../services/usage.service';

/** A tela está sempre em exatamente um destes estados. */
type ViewState =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'empty'; developerId: string }
  | { status: 'error'; message: string }
  | { status: 'success'; summary: UsageSummary; page: EventPage; dashboard: Dashboard | null };

/** Situação do botão "Carregar mais", independente do resto da tela. */
interface LoadMoreState {
  loading: boolean;
  error: string;
}

const LOAD_MORE_IDLE: LoadMoreState = { loading: false, error: '' };

/** Tela de consumo de uma pessoa: faz as consultas, guarda o estado e o distribui aos componentes. */
@Component({
  selector: 'app-usage-page',
  imports: [SearchForm, SummaryCards, BudgetCard, DailyChart, ToolTable, TipsBox, EventList],
  templateUrl: './usage-page.html',
  styleUrl: './usage-page.css',
})
export class UsagePage {
  private readonly usage = inject(UsageService);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly queries = new Subject<UsageQuery>();
  private lastQuery?: UsageQuery;

  protected readonly state = signal<ViewState>({ status: 'idle' });
  protected readonly more = signal<LoadMoreState>(LOAD_MORE_IDLE);
  protected readonly monthLabel = monthLabel;
  protected readonly initialQuery = this.queryFromUrl();

  constructor() {
    // switchMap cancela a consulta anterior: uma resposta atrasada nunca
    // substitui o resultado da consulta mais nova.
    this.queries
      .pipe(
        switchMap((query) => this.load(query)),
        takeUntilDestroyed(),
      )
      .subscribe((state) => this.state.set(state));

    if (this.initialQuery) {
      this.search(this.initialQuery);
    }
  }

  /** Inicia uma nova consulta. */
  protected search(query: UsageQuery): void {
    this.lastQuery = query;
    this.more.set(LOAD_MORE_IDLE);
    this.queries.next(query);
    // Guarda a consulta na URL: atualizar a página ou compartilhar o link a repete.
    void this.router.navigate([], {
      queryParams: { developer: query.developerId, month: query.month },
      replaceUrl: true,
    });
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

  /** Lê a consulta da URL, usada nos links da visão administrativa. */
  private queryFromUrl(): UsageQuery | undefined {
    const params = this.route.snapshot.queryParamMap;
    const developerId = params.get('developer')?.trim();
    const month = params.get('month') ?? '';
    return developerId && /^\d{4}-(0[1-9]|1[0-2])$/.test(month)
      ? { developerId, month }
      : undefined;
  }

  /** Busca tudo em paralelo e converte o resultado em um estado da tela. */
  private load({ developerId, month }: UsageQuery): Observable<ViewState> {
    return forkJoin({
      summary: this.usage.getSummary(developerId, month),
      page: this.usage.getEvents(developerId),
      // O dashboard é um complemento: se falhar, o resto da tela continua funcionando.
      dashboard: this.usage.getDashboard(developerId, month).pipe(catchError(() => of(null))),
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
