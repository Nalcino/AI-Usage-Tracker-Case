import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { NewCredit, NewDeveloper, TeamUsage } from '../models/budget.model';

const ADMIN_URL = '/api/admin/developers';

/** Operações da visão administrativa. */
@Injectable({ providedIn: 'root' })
export class AdminService {
  private readonly http = inject(HttpClient);

  /** Busca consumo e orçamento de todas as pessoas em um mês (AAAA-MM). */
  getTeam(month: string): Observable<TeamUsage> {
    return this.http.get<TeamUsage>(ADMIN_URL, { params: { month } });
  }

  /** Cadastra uma pessoa com seu limite mensal. */
  createDeveloper(developer: NewDeveloper): Observable<unknown> {
    return this.http.post(ADMIN_URL, developer);
  }

  /** Troca o limite mensal de uma pessoa. */
  updateLimit(developerId: string, limit: number): Observable<unknown> {
    return this.http.put(`${ADMIN_URL}/${encodeURIComponent(developerId)}/limit`, {
      monthly_limit_usd: limit,
    });
  }

  /** Libera um crédito extra para uma pessoa. */
  addCredit(developerId: string, credit: NewCredit): Observable<unknown> {
    return this.http.post(`${ADMIN_URL}/${encodeURIComponent(developerId)}/credits`, credit);
  }
}
