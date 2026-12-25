import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { EventPage, UsageSummary } from '../models/usage.model';

/** Único ponto do frontend que conhece os endpoints da API. */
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

  /** Monta o endereço da pessoa. "/api" é redirecionado para a API pelo proxy. */
  private developerUrl(developerId: string): string {
    return `/api/developers/${encodeURIComponent(developerId)}`;
  }
}
