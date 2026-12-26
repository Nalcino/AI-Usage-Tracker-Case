import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { UsageService } from '../../src/app/services/usage.service';
import { makePage, makeSummary } from '../fixtures';

describe('UsageService', () => {
  let service: UsageService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(UsageService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('busca o resumo do mês informado', () => {
    let result: unknown;
    service.getSummary('dev-123', '2026-12').subscribe((summary) => (result = summary));

    const request = http.expectOne('/api/developers/dev-123/summary?month=2026-12');
    expect(request.request.method).toBe('GET');
    request.flush(makeSummary());
    expect(result).toEqual(makeSummary());
  });

  it('envia o token só ao pedir as próximas páginas', () => {
    service.getEvents('dev-123').subscribe();
    http.expectOne('/api/developers/dev-123/events?limit=10').flush(makePage([]));

    service.getEvents('dev-123', 'abc').subscribe();
    http.expectOne('/api/developers/dev-123/events?limit=10&next_token=abc').flush(makePage([]));
  });

  it('codifica caracteres especiais do ID na URL', () => {
    service.getEvents('time a/b?').subscribe();
    http.expectOne('/api/developers/time%20a%2Fb%3F/events?limit=10').flush(makePage([]));
  });
});
