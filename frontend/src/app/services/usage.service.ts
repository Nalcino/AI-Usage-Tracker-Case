import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { Dashboard } from '../models/budget.model';
import { EventPage, UsageSummary } from '../models/usage.model';

/** Consultas de consumo de uma pessoa. */
@Injectable({ providedIn: 'root' })
export class UsageService {
  private readonly http = inject(HttpClient);

  /** Busca o resumo de uma pessoa em um mês (AAAA-MM). */
  getSummary(developerId: string, month: string): Observable<UsageSummary> {
    return this.http.get<UsageSummary>(`${this.developerUrl(developerId)}/summary`, {
      params: { month },
    });
  }

  /** Busca uma página de eventos; o token vem da página anterior. */
  getEvents(developerId: string, nextToken?: string): Observable<EventPage> {
    return this.http.get<EventPage>(`${this.developerUrl(developerId)}/events`, {
      params: nextToken ? { limit: 10, next_token: nextToken } : { limit: 10 },
    });
  }

  /** Busca orçamento, créditos e consumo diário de uma pessoa em um mês. */
  getDashboard(developerId: string, month: string): Observable<Dashboard> {
    return this.http.get<Dashboard>(`${this.developerUrl(developerId)}/dashboard`, {
      params: { month },
    });
  }

  /** Monta o endereço da pessoa. "/api" é redirecionado para a API pelo proxy. */
  private developerUrl(developerId: string): string {
    return `/api/developers/${encodeURIComponent(developerId)}`;
  }
}
