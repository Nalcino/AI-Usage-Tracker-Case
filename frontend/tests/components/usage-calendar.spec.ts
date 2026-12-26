import { TestBed } from '@angular/core/testing';

import { appConfig } from '../../src/app/app.config';
import { UsageCalendar } from '../../src/app/components/usage-calendar/usage-calendar';
import { makeDashboard } from '../fixtures';

describe('UsageCalendar', () => {
  it('mostra todos os dias, começa no de maior gasto e detalha o dia escolhido', async () => {
    TestBed.configureTestingModule({ providers: appConfig.providers });
    const fixture = TestBed.createComponent(UsageCalendar);
    fixture.componentRef.setInput('month', '2026-12');
    fixture.componentRef.setInput('daily', makeDashboard().daily);
    await fixture.whenStable();

    const element = fixture.nativeElement as HTMLElement;
    /** Texto do detalhe, com os espaços normalizados. */
    const detail = () => element.querySelector('.detail')!.textContent!.replace(/\s+/g, ' ');

    const days = element.querySelectorAll<HTMLElement>('.day');
    expect(days.length).toBe(31);
    // 01/12/2026 é terça-feira: terceira coluna, com a semana começando no domingo.
    expect(days[0].style.gridColumnStart).toBe('3');
    // Só os dias com uso podem ser escolhidos.
    expect(element.querySelectorAll('button').length).toBe(2);
    expect(detail()).toContain('Dia 31: US$ 63,80');

    days[2].click();
    await fixture.whenStable();
    expect(detail()).toContain('Dia 3: US$ 30,00');
    expect(detail()).toContain('GitHub Copilot US$ 10,00');
  });
});
