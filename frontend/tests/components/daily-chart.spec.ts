import { TestBed } from '@angular/core/testing';

import { appConfig } from '../../src/app/app.config';
import { DailyChart } from '../../src/app/components/daily-chart/daily-chart';
import { makeDashboard } from '../fixtures';

describe('DailyChart', () => {
  it('desenha todos os dias do mês e detalha o dia apontado', async () => {
    TestBed.configureTestingModule({ providers: appConfig.providers });
    const fixture = TestBed.createComponent(DailyChart);
    fixture.componentRef.setInput('month', '2026-12');
    fixture.componentRef.setInput('daily', makeDashboard().daily);
    await fixture.whenStable();

    const element = fixture.nativeElement as HTMLElement;
    const columns = element.querySelectorAll('.column');
    expect(columns.length).toBe(31);
    expect(columns[2].querySelectorAll('.stack span').length).toBe(2);

    columns[2].dispatchEvent(new Event('mouseenter'));
    await fixture.whenStable();
    const tooltip = element.querySelector('.tooltip')!.textContent!.replace(/\s+/g, ' ');
    expect(tooltip).toContain('Dia 3');
    expect(tooltip).toContain('GitHub Copilot');
    expect(tooltip).toContain('US$ 30,00');
  });
});
