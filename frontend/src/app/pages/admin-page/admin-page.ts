import { Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { Subject, catchError, map, of, startWith, switchMap } from 'rxjs';

import { BudgetBar } from '../../components/budget-bar/budget-bar';
import { DeveloperCard } from '../../components/developer-card/developer-card';
import { DeveloperForm } from '../../components/developer-form/developer-form';
import { TeamUsage } from '../../models/budget.model';
import { AdminService } from '../../services/admin.service';
import { toErrorMessage } from '../../services/api-error';
import { usedPercent } from '../../services/budget';
import { recentMonths } from '../../services/month';
import { teamByTool } from '../../services/team';

/** Resultado de uma carga do time. */
type LoadState = { status: 'loading' | 'success' } | { status: 'error'; message: string };

type SortOrder = 'name' | 'spent' | 'percent';

/** Visão administrativa: consumo do time, cadastro, limites e créditos. */
@Component({
  selector: 'app-admin-page',
  imports: [FormsModule, BudgetBar, DeveloperCard, DeveloperForm],
  templateUrl: './admin-page.html',
  styleUrl: './admin-page.css',
})
export class AdminPage {
  private readonly admin = inject(AdminService);
  private readonly requests = new Subject<string>();

  protected readonly months = recentMonths(new Date(), 24);
  protected readonly month = signal(this.months[0].value);
  protected readonly search = signal('');
  protected readonly order = signal<SortOrder>('name');
  protected readonly notice = signal('');

  protected readonly load = signal<LoadState>({ status: 'loading' });
  // Fica fora de LoadState para a lista continuar na tela durante uma recarga.
  protected readonly team = signal<TeamUsage | null>(null);
  protected readonly byTool = computed(() => teamByTool(this.team()?.items ?? []));

  /** Pessoas que passam na busca, na ordem escolhida. */
  protected readonly developers = computed(() => {
    const term = normalize(this.search());
    const order = this.order();
    return (this.team()?.items ?? [])
      .filter((d) => normalize(`${d.name} ${d.developer_id}`).includes(term))
      .sort((a, b) => {
        switch (order) {
          case 'spent':
            return b.budget.spent_usd - a.budget.spent_usd;
          case 'percent':
            return usedPercent(b.budget) - usedPercent(a.budget);
          case 'name':
            return a.name.localeCompare(b.name, 'pt-BR');
        }
      });
  });

  constructor() {
    this.requests
      .pipe(
        switchMap((month) =>
          this.admin.getTeam(month).pipe(
            map((team) => ({ load: { status: 'success' } as LoadState, team })),
            catchError((error: unknown) =>
              of({
                load: { status: 'error', message: toErrorMessage(error) } as LoadState,
                team: null,
              }),
            ),
            startWith({ load: { status: 'loading' } as LoadState, team: undefined }),
          ),
        ),
        takeUntilDestroyed(),
      )
      .subscribe(({ load, team }) => {
        this.load.set(load);
        if (team !== undefined) {
          this.team.set(team);
        }
      });
    this.reload();
  }

  /** Troca o mês exibido. */
  protected changeMonth(month: string): void {
    this.month.set(month);
    this.team.set(null);
    this.reload();
  }

  /** Busca os dados de novo e mostra um aviso, se houver. */
  protected reload(notice = ''): void {
    this.notice.set(notice);
    this.requests.next(this.month());
  }
}

/** Ignora maiúsculas e acentos, para "fabio" encontrar "Fábio". */
function normalize(text: string): string {
  return text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
    .trim();
}
