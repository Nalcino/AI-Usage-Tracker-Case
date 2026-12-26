import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { appConfig } from '../../src/app/app.config';
import { AdminPage } from '../../src/app/pages/admin-page/admin-page';
import { makeDeveloper } from '../fixtures';

const TEAM = {
  month: '2026-12',
  budget: {
    monthly_limit_usd: 200,
    credits_usd: 0,
    total_usd: 200,
    spent_usd: 130,
    blocked: false,
  },
  items: [makeDeveloper('dev-1', 'Fábio Nunes', 100), makeDeveloper('dev-2', 'Ana Lima', 30)],
};

describe('AdminPage', () => {
  let fixture: ComponentFixture<AdminPage>;
  let http: HttpTestingController;
  let element: HTMLElement;

  beforeEach(async () => {
    TestBed.configureTestingModule({
      providers: [...appConfig.providers, provideHttpClientTesting()],
    });
    fixture = TestBed.createComponent(AdminPage);
    http = TestBed.inject(HttpTestingController);
    element = fixture.nativeElement;
    await respondTeam();
  });

  afterEach(() => http.verify());

  /** Responde à consulta do time. */
  async function respondTeam() {
    http.expectOne((r) => r.method === 'GET').flush(TEAM);
    await fixture.whenStable();
  }

  /** Nomes na ordem em que aparecem. */
  const names = () =>
    [...element.querySelectorAll('article h2')].map((h) => h.firstChild!.textContent!.trim());

  /** Preenche um campo como faria quem usa a tela. */
  async function fill(field: Element, value: string, event = 'input') {
    (field as HTMLInputElement).value = value;
    field.dispatchEvent(new Event(event));
    await fixture.whenStable();
  }

  /** Clica no primeiro botão com o texto informado. */
  async function click(label: string) {
    [...element.querySelectorAll('button')].find((b) => b.textContent!.includes(label))!.click();
    await fixture.whenStable();
  }

  it('ordena por consumo', async () => {
    await fill(element.querySelectorAll('select')[1], 'spent', 'change');
    expect(names()).toEqual(['Fábio Nunes', 'Ana Lima']);
    await fill(element.querySelectorAll('select')[1], 'name', 'change');
    expect(names()).toEqual(['Ana Lima', 'Fábio Nunes']);
  });

  it('lista por nome e busca sem acento', async () => {
    expect(names()).toEqual(['Ana Lima', 'Fábio Nunes']);
    expect(element.textContent).toContain('Bloqueado');

    await fill(element.querySelector('input[type=search]')!, 'fabio');
    expect(names()).toEqual(['Fábio Nunes']);
  });

  it('libera um crédito e recarrega a lista', async () => {
    await click('Adicionar crédito');
    await fill(element.querySelector('article input[type=number]')!, '25.5');
    await click('Liberar crédito');

    const request = http.expectOne('/api/admin/developers/dev-2/credits');
    expect(request.request.body).toMatchObject({ amount_usd: 25.5, reason: '' });
    expect(request.request.body.credit_id).toMatch(/^[0-9a-f-]{36}$/);
    request.flush({});
    await respondTeam();
    expect(element.textContent).toContain('Crédito liberado para Ana Lima.');
  });

  it('repete o mesmo credit_id ao tentar de novo depois de um erro', async () => {
    await click('Adicionar crédito');
    await click('Liberar crédito');
    const first = http.expectOne((r) => r.method === 'POST');
    first.error(new ProgressEvent('error'));
    await fixture.whenStable();
    expect(element.textContent).toContain('Não foi possível consultar a API');

    await click('Liberar crédito');
    const second = http.expectOne((r) => r.method === 'POST');
    expect(second.request.body.credit_id).toBe(first.request.body.credit_id);
  });

  it('troca o limite a partir do valor atual', async () => {
    await click('Editar limite');
    const input = element.querySelector<HTMLInputElement>('article input[type=number]')!;
    expect(input.value).toBe('100');

    await fill(input, '-1');
    await click('Salvar limite');
    expect(element.textContent).toContain('Informe um limite maior ou igual a 0.');

    await fill(input, '150');
    await click('Salvar limite');
    const request = http.expectOne('/api/admin/developers/dev-2/limit');
    expect(request.request.body).toEqual({ monthly_limit_usd: 150 });
    request.flush({});
    await respondTeam();
  });

  it('explica que o crédito é somado ao limite', async () => {
    const withCredit = makeDeveloper('dev-3', 'Zeca Dias', 10);
    withCredit.budget = { ...withCredit.budget, credits_usd: 50, total_usd: 150 };
    fixture.componentRef.instance['reload']();
    http.expectOne((r) => r.method === 'GET').flush({ ...TEAM, items: [withCredit] });
    await fixture.whenStable();

    await click('Editar limite');
    const text = element.querySelector('article')!.textContent!.replace(/\s+/g, ' ');
    expect(text).toContain('US$ 10,00 de US$ 150,00');
    expect(text).toContain('Limite de US$ 100,00 + US$ 50,00 de crédito');
    expect(text).toContain('Os créditos do mês (US$ 50,00) são somados a este valor.');
  });

  it('mostra o motivo quando a API recusa o cadastro', async () => {
    const [id, name] = element.querySelectorAll('app-developer-form input');
    await fill(id, 'dev-1');
    await fill(name, 'Repetida');
    await click('Cadastrar');
    http
      .expectOne((r) => r.method === 'POST')
      .flush(
        { errors: [{ field: 'developer_id', message: 'já está cadastrado' }] },
        { status: 409, statusText: 'Conflict' },
      );
    await fixture.whenStable();
    expect(element.textContent).toContain('developer_id já está cadastrado');
  });
});
