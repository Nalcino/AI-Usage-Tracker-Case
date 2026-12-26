import { Budget } from '../../src/app/models/budget.model';
import { budgetStatus, daysInMonth, forecast, usedPercent } from '../../src/app/services/budget';

/** Cria um orçamento com o total e o gasto informados. */
const budget = (total_usd: number, spent_usd: number): Budget => ({
  monthly_limit_usd: total_usd,
  credits_usd: 0,
  total_usd,
  spent_usd,
  blocked: false,
});

describe('orçamento', () => {
  it('muda de situação em 80% e em 100%', () => {
    expect(budgetStatus(budget(100, 79.9)).level).toBe('ok');
    expect(budgetStatus(budget(100, 80)).level).toBe('warning');
    expect(budgetStatus(budget(100, 100)).level).toBe('exceeded');
  });

  it('mostra o bloqueio decidido pela API', () => {
    expect(budgetStatus({ ...budget(100, 100), blocked: true }).label).toContain('Bloqueado');
  });

  it('não divide por zero quando não há orçamento', () => {
    expect(usedPercent(budget(0, 0))).toBe(0);
    expect(usedPercent(budget(0, 5))).toBe(100);
  });

  it('conhece o tamanho dos meses, inclusive em ano bissexto', () => {
    expect(daysInMonth('2026-12')).toBe(31);
    expect(daysInMonth('2028-02')).toBe(29);
  });

  it('projeta só o mês corrente', () => {
    const now = new Date('2026-12-10T12:00:00Z');
    expect(forecast('2026-12', 50, now)).toEqual({ projectedUsd: 155, daysToRenewal: 22 });
    expect(forecast('2026-11', 50, now)).toBeNull();
  });
});
