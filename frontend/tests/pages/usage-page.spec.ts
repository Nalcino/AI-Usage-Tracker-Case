import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { appConfig } from '../../src/app/app.config';
import { UsagePage } from '../../src/app/pages/usage-page/usage-page';
import { makeDashboard, makePage, makeSummary } from '../fixtures';

const EVENTS_URL = '/developers/dev-123/events';

describe('UsagePage', () => {
  let fixture: ComponentFixture<UsagePage>;
  let http: HttpTestingController;

  beforeEach(async () => {
    TestBed.configureTestingModule({
      providers: [...appConfig.providers, provideHttpClientTesting()],
    });
    fixture = TestBed.createComponent(UsagePage);
    http = TestBed.inject(HttpTestingController);
    await fixture.whenStable();
  });

  /** Texto visível, com os espaços normalizados (a moeda usa espaço especial). */
  const text = () => (fixture.nativeElement as HTMLElement).textContent!.replace(/\s+/g, ' ');

  /** Localiza um botão pelo texto. */
  const button = (label: string) =>
    [...(fixture.nativeElement as HTMLElement).querySelectorAll('button')].find((b) =>
      b.textContent!.includes(label),
    );

  /** Consulta uma pessoa pelo formulário, como faria quem usa a tela. */
  async function search(developerId = 'dev-123') {
    const input = (fixture.nativeElement as HTMLElement).querySelector('input')!;
    input.value = developerId;
    input.dispatchEvent(new Event('input'));
    fixture.nativeElement.querySelector('form').dispatchEvent(new Event('submit'));
    await fixture.whenStable();
  }

  /** Requests pendentes cujo endereço contém o trecho informado. */
  const pending = (part: string) => http.match((r) => r.url.includes(part));

  /** Responde às três consultas de uma busca. */
  async function respond(summary = makeSummary(), page = makePage(['e1'])) {
    pending('/summary').at(-1)!.flush(summary);
    pending('/events').at(-1)!.flush(page);
    pending('/dashboard').at(-1)!.flush(makeDashboard());
    await fixture.whenStable();
  }

  it('mostra o carregamento e depois os dados', async () => {
    expect(text()).toContain('Informe um ID');

    await search();
    expect(text()).toContain('Carregando consumo');

    await respond();
    expect(text()).not.toContain('Carregando consumo');
    expect(text()).toContain('Ana Lima · dezembro de 2026');
    expect(text()).toContain('US$ 1.182,40');
    expect(text()).toContain('15/12/2026 10:30');
    expect(text()).toContain('40,5 ACUs');
    // Evento à 01h UTC: não pode aparecer como 30/11 no fuso do Brasil.
    expect(text()).toContain('01/12/2026 01:00');
  });

  it('mostra o estado vazio quando a API responde 404', async () => {
    await search();
    pending('/events');
    pending('/summary')[0].flush({ errors: [] }, { status: 404, statusText: 'Not Found' });
    await fixture.whenStable();
    expect(text()).toContain('Nenhum evento encontrado para dev-123');
  });

  it('avisa quando a pessoa não teve uso no mês, mas mantém os eventos', async () => {
    await search();
    await respond(
      makeSummary({ total_events: 0, total_cost_usd: 0, by_tool: {}, last_activity: null }),
    );
    expect(text()).toContain('Nenhum consumo registrado neste mês.');
    expect(text()).toContain('01/12/2026 01:00');
  });

  it('mostra a mensagem de validação da API', async () => {
    await search();
    pending('/events');
    pending('/summary')[0].flush(
      { errors: [{ field: 'month', message: 'deve estar no formato AAAA-MM' }] },
      { status: 400, statusText: 'Bad Request' },
    );
    await fixture.whenStable();
    expect(text()).toContain('month deve estar no formato AAAA-MM');
  });

  it('mostra erro com a API fora do ar e permite tentar de novo', async () => {
    await search();
    pending('/events');
    pending('/summary')[0].error(new ProgressEvent('error'));
    await fixture.whenStable();
    expect(text()).toContain('Não foi possível consultar a API');

    button('Tentar novamente')!.click();
    await fixture.whenStable();
    await respond();
    expect(text()).toContain('US$ 1.182,40');
  });

  it('carrega mais eventos sem perder os anteriores', async () => {
    await search();
    await respond(makeSummary(), makePage(['e1', 'e2'], 'token-2'));

    button('Carregar mais')!.click();
    await fixture.whenStable();
    const [request] = pending(EVENTS_URL);
    expect(request.request.params.get('next_token')).toBe('token-2');
    request.flush(makePage(['e3']));
    await fixture.whenStable();

    const rows = fixture.nativeElement.querySelectorAll('app-event-list tbody tr');
    expect(rows.length).toBe(3);
    expect(button('Carregar mais')).toBeUndefined();
  });

  it('ignora a resposta atrasada de uma consulta anterior', async () => {
    await search('dev-antigo');
    const oldSummary = pending('/dev-antigo/summary')[0];
    pending('/dev-antigo/events');

    await search('dev-123');
    expect(oldSummary.cancelled).toBe(true);
    await respond();
    expect(text()).toContain('Ana Lima ·');
  });

  it('mostra orçamento, créditos, dicas e o Claude sem consumo', async () => {
    await search();
    await respond();
    expect(text()).toContain('de US$ 170,00');
    expect(text()).toContain('Restam US$ 76,20.');
    expect(text()).toContain('Migração de projeto');
    expect(text()).toContain('Dicas de consumo inteligente');
    expect(text()).toContain('Claude Indisponível no momento');
  });

  it('avisa e marca as ferramentas quando a cota é atingida', async () => {
    await search();
    await respond();
    expect(text()).not.toContain('Uso de IA bloqueado');

    await search();
    const dashboard = makeDashboard();
    dashboard.budget!.blocked = true;
    pending('/summary').at(-1)!.flush(makeSummary());
    pending('/events')
      .at(-1)!
      .flush(makePage(['e1']));
    pending('/dashboard').at(-1)!.flush(dashboard);
    await fixture.whenStable();
    expect(text()).toContain('Uso de IA bloqueado: a cota de dezembro de 2026 foi atingida.');
    expect(text()).toContain('Devin Bloqueado');
  });

  it('continua funcionando se só o dashboard falhar', async () => {
    await search();
    pending('/summary')[0].flush(makeSummary());
    pending('/events')[0].flush(makePage(['e1']));
    pending('/dashboard')[0].flush(null, { status: 500, statusText: 'Error' });
    await fixture.whenStable();
    expect(text()).toContain('Não foi possível carregar o orçamento');
    expect(text()).toContain('US$ 1.182,40');
  });
});
